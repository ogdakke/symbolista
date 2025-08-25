package counter

import (
	"fmt"
	"os"
	"time"

	"github.com/ogdakke/symbolista/internal/domain"
	"github.com/ogdakke/symbolista/internal/logger"
	"github.com/ogdakke/symbolista/internal/output"
)

func AnalyzeSymbols(
	directory string,
	workerCount int,
	includeDotfiles bool,
	asciiOnly bool,
	sequenceConfig domain.SequenceConfig,
	progressCallback func(filesFound, filesProcessed int),
	topNSeq int,
) (domain.AnalysisResult, error) {
	analyzer := NewAnalysisService(
		workerCount,
		includeDotfiles,
		asciiOnly,
		sequenceConfig,
		progressCallback,
		topNSeq,
	)

	return analyzer.AnalyzeDirectory(directory)
}

func CountSymbolsConcurrent(
	outputter *output.Outputter,
	directory, format string,
	showPercentages bool,
	workerCount int,
	includeDotfiles bool,
	asciiOnly bool,
	includeMetadata bool,
	topNSeq int,
	countSequences bool,
) {

	var progressFunc func(int, int)

	progressFunc = func(filesFound, filesProcessed int) {
		fmt.Fprintf(os.Stderr, "\rFiles found: %d, Processed: %d", filesFound, filesProcessed)
	}

	sequenceConfig := domain.SequenceConfig{
		Enabled:   countSequences,
		MinLength: 2,
		MaxLength: 3,
		Threshold: 2,
	}

	result, err := AnalyzeSymbols(directory, workerCount, includeDotfiles, asciiOnly, sequenceConfig, progressFunc, topNSeq)

	fmt.Fprintf(os.Stderr, "\n")

	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}

	outputStart := time.Now()
	outputter.Output(format, result, showPercentages, directory, includeMetadata)
	outputDuration := time.Since(outputStart)

	result.Timing.OutputDuration = outputDuration
	totalDuration := result.Timing.TotalDuration + outputDuration

	fmt.Fprintf(os.Stderr, "Files/directories ignored: %d\n", result.FilesIgnored)
	fmt.Fprintf(os.Stderr, "Total characters: %d\n", result.TotalChars)
	fmt.Fprintf(os.Stderr, "Unique characters: %d\n", result.UniqueChars)

	if logger.GetVerbosity() > 0 {
		fmt.Fprintf(os.Stderr, "\nTiming Breakdown:\n")
		fmt.Fprintf(os.Stderr, "  Gitignore initialization: %s\n", result.Timing.GitignoreDuration)
		fmt.Fprintf(os.Stderr, "  File traversal & counting: %s\n", result.Timing.TraversalDuration)
		fmt.Fprintf(os.Stderr, "  Sorting results: %s\n", result.Timing.SortingDuration)
		fmt.Fprintf(os.Stderr, "  Output formatting: %s\n", result.Timing.OutputDuration)
	}
	fmt.Fprintf(os.Stderr, "Total time: %s\n", totalDuration)
}
