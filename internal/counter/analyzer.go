package counter

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/ogdakke/symbolista/internal/domain"
	"github.com/ogdakke/symbolista/internal/ignorer"
	"github.com/ogdakke/symbolista/internal/logger"
	"github.com/ogdakke/symbolista/internal/traversal"
)

type AnalysisService struct {
	workerCount      int
	includeDotfiles  bool
	asciiOnly        bool
	sequenceConfig   domain.SequenceConfig
	progressCallback func(filesFound, filesProcessed int)
	topNSeq          int
	ignoreGlob       []string
}

func NewAnalysisService(
	workerCount int,
	includeDotfiles bool,
	asciiOnly bool,
	sequenceConfig domain.SequenceConfig,
	progressCallback func(filesFound, filesProcessed int),
	topNSeq int,
	ignoreGlob []string,
) *AnalysisService {
	return &AnalysisService{
		workerCount:      workerCount,
		includeDotfiles:  includeDotfiles,
		asciiOnly:        asciiOnly,
		sequenceConfig:   sequenceConfig,
		progressCallback: progressCallback,
		topNSeq:          topNSeq,
		ignoreGlob:       ignoreGlob,
	}
}

func (a *AnalysisService) AnalyzeDirectory(directory string) (domain.AnalysisResult, error) {
	startTime := time.Now()

	matcher, err := a.initializeFileMatcher(directory)
	if err != nil {
		return domain.AnalysisResult{}, fmt.Errorf("could not initialize file matcher: %w", err)
	}

	result, err := a.performTraversal(directory, matcher)
	if err != nil {
		return domain.AnalysisResult{}, fmt.Errorf("error processing files: %w", err)
	}

	counts, sequenceCounts := a.processCounts(result)
	timing := a.calculateTiming(startTime, matcher, result)

	return domain.AnalysisResult{
		CharCounts:      counts,
		SequenceCounts:  sequenceCounts,
		FilesFound:      result.FilesFound,
		FilesIgnored:    result.FilesIgnored,
		TotalChars:      result.TotalChars,
		UniqueChars:     len(result.CharMap),
		UniqueSequences: len(result.SequenceMap2) + len(result.SequenceMap3),
		Timing:          timing,
	}, nil
}

func (a *AnalysisService) initializeFileMatcher(directory string) (*ignorer.TimingMatcher, error) {
	logger.Info("Initializing file matcher", "directory", directory, "includeDotfiles", a.includeDotfiles, "customPatterns", len(a.ignoreGlob))

	matcher, err := ignorer.NewMatcherWithTiming(directory, a.includeDotfiles, a.ignoreGlob)
	if err != nil {
		logger.Error("Could not initialize file matcher", "error", err)
		return nil, err
	}

	logger.Debug("File matcher created successfully", "initial_duration", matcher.GetLoadTime())
	return matcher, nil
}

func (a *AnalysisService) performTraversal(directory string, matcher *ignorer.TimingMatcher) (traversal.ConcurrentResult, error) {
	logger.Info("Starting concurrent file traversal and character counting")
	traversalStart := time.Now()

	result, err := traversal.WalkDirectoryConcurrent(
		directory,
		matcher.Matcher,
		a.workerCount,
		a.asciiOnly,
		a.sequenceConfig,
		a.progressCallback,
	)

	traversalDuration := time.Since(traversalStart)

	if err != nil {
		logger.Error("Error during file processing", "error", err, "duration", traversalDuration)
		return traversal.ConcurrentResult{}, err
	}

	logger.Info("File processing completed",
		"files_found", result.FilesFound,
		"files_processed", result.FileCount,
		"files_ignored", result.FilesIgnored,
		"total_characters", result.TotalChars,
		"unique_characters", len(result.CharMap),
		"traversal_duration", traversalDuration)

	return result, nil
}

func (a *AnalysisService) processCounts(result traversal.ConcurrentResult) (domain.CharCounts, domain.SequenceCounts) {
	sortingStart := time.Now()

	counts := a.processCharacterCounts(result.CharMap, result.TotalChars)
	sequenceCounts := a.processSequenceCounts(result.SequenceMap2, result.SequenceMap3)

	sortingDuration := time.Since(sortingStart)
	logger.Debug("Counts sorted",
		"unique_chars", len(counts),
		"unique_sequences", len(sequenceCounts),
		"duration", sortingDuration)

	return counts, sequenceCounts
}

func (a *AnalysisService) processCharacterCounts(charMap map[rune]int, totalChars int) domain.CharCounts {
	var counts domain.CharCounts
	for char, count := range charMap {
		percentage := float64(count) / float64(totalChars) * 100
		counts = append(counts, domain.CharCount{
			Char:       strings.ToLower(string(char)),
			Count:      count,
			Percentage: percentage,
		})
	}
	sort.Sort(counts)
	return counts
}

func (a *AnalysisService) processSequenceCounts(sequenceMap2 map[uint16]uint32, sequenceMap3 map[uint32]uint32) domain.SequenceCounts {
	sequenceMap := make(map[string]int)

	for k2, count := range sequenceMap2 {
		seq := string([]byte{byte(k2 >> 8), byte(k2)})
		sequenceMap[seq] = int(count)
	}
	for k3, count := range sequenceMap3 {
		seq := string([]byte{byte(k3 >> 16), byte(k3 >> 8), byte(k3)})
		sequenceMap[seq] = int(count)
	}

	var sequenceCounts domain.SequenceCounts
	totalSequences := 0
	for _, count := range sequenceMap {
		totalSequences += count
	}

	for sequence, count := range sequenceMap {
		if count >= a.sequenceConfig.Threshold {
			percentage := float64(count) / float64(totalSequences) * 100
			sequenceCounts = append(sequenceCounts, domain.SequenceCount{
				Sequence:   sequence,
				Count:      count,
				Percentage: percentage,
			})
		}
	}
	sort.Sort(sequenceCounts)

	if a.topNSeq > 0 && len(sequenceCounts) > a.topNSeq {
		sequenceCounts = sequenceCounts[:a.topNSeq]
	}

	return sequenceCounts
}

func (a *AnalysisService) calculateTiming(startTime time.Time, matcher *ignorer.TimingMatcher, result traversal.ConcurrentResult) domain.TimingBreakdown {
	totalDuration := time.Since(startTime)
	matcherDuration := matcher.GetTotalTime()

	timing := domain.TimingBreakdown{
		TotalDuration:     totalDuration,
		GitignoreDuration: matcherDuration,
		TraversalDuration: totalDuration - matcherDuration,
		SortingDuration:   0,
		OutputDuration:    0,
	}

	logger.Info("Analysis completed",
		"total_duration", totalDuration,
		"matcher_duration", matcherDuration,
		"traversal_duration", timing.TraversalDuration)

	return timing
}
