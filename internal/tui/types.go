package tui

import (
	"github.com/NimbleMarkets/ntcharts/barchart"
	"github.com/ogdakke/symbolista/internal/domain"
)

type FilterMode int

const (
	FilterAll FilterMode = iota
	FilterLettersNumbers
	FilterSymbols
)

type LabelMode int

const (
	LabelCount LabelMode = iota
	LabelPercentage
)

type ViewMode int

const (
	ViewCharacters ViewMode = iota
	ViewSequences
	ViewBigrams
	ViewTrigrams
)

type Model struct {
	directory       string
	showPercentages bool
	workerCount     int
	includeDotfiles bool
	asciiOnly       bool
	topNSeq         int
	countSeq        bool
	ignoreGlob      []string

	charCounts        domain.CharCounts
	sequenceCounts    domain.SequenceCounts
	filteredCounts    domain.CharCounts
	filteredSequences domain.SequenceCounts

	chart             barchart.Model
	ready             bool
	loading           bool
	err               error
	filterMode        FilterMode
	viewMode          ViewMode
	excludeWhitespace bool

	width  int
	height int

	// Horizontal scrolling
	scrollOffset int
	maxVisible   int

	// Label display mode
	labelMode LabelMode

	// File statistics and timing
	result domain.AnalysisResult

	// Progress tracking
	filesFound     int
	filesProcessed int
	progressChan   chan progressMsg
}

func NewModel(
	directory string,
	showPercentages bool,
	workerCount int,
	includeDotfiles bool,
	asciiOnly bool,
	topNSeq int,
	countSeq bool,
	ignoreGlob []string,
) Model {
	return Model{
		directory:         directory,
		showPercentages:   showPercentages,
		workerCount:       workerCount,
		includeDotfiles:   includeDotfiles,
		asciiOnly:         asciiOnly,
		topNSeq:           topNSeq,
		loading:           true,
		filterMode:        FilterAll,
		viewMode:          ViewCharacters,
		excludeWhitespace: true,
		countSeq:          countSeq,
		ignoreGlob:        ignoreGlob,
	}
}

func NewModelFromJSON(jsonOutput domain.JSONOutput) Model {
	model := Model{
		directory:         "from JSON file",
		showPercentages:   true,
		charCounts:        jsonOutput.Result.Characters,
		sequenceCounts:    jsonOutput.Result.Sequences,
		ready:             true,
		loading:           false,
		filterMode:        FilterAll,
		viewMode:          ViewCharacters,
		excludeWhitespace: true,
		countSeq:          jsonOutput.Result.Sequences != nil,
	}

	if jsonOutput.Metadata != nil {
		model.directory = jsonOutput.Metadata.Directory
		model.result = domain.AnalysisResult{
			CharCounts:      jsonOutput.Result.Characters,
			SequenceCounts:  jsonOutput.Result.Sequences,
			FilesFound:      jsonOutput.Metadata.FilesFound,
			FilesIgnored:    jsonOutput.Metadata.FilesIgnored,
			TotalChars:      jsonOutput.Metadata.TotalCharacters,
			UniqueChars:     jsonOutput.Metadata.UniqueChars,
			UniqueSequences: len(jsonOutput.Result.Sequences),
			Timing:          jsonOutput.Metadata.Timing,
		}
	} else {
		totalChars := 0
		for _, c := range jsonOutput.Result.Characters {
			totalChars += c.Count
		}
		model.result = domain.AnalysisResult{
			CharCounts:      jsonOutput.Result.Characters,
			SequenceCounts:  jsonOutput.Result.Sequences,
			FilesFound:      0,
			FilesIgnored:    0,
			TotalChars:      totalChars,
			UniqueChars:     len(jsonOutput.Result.Characters),
			UniqueSequences: len(jsonOutput.Result.Sequences),
		}
	}

	return model
}

type analysisCompleteMsg struct {
	result domain.AnalysisResult
	err    error
}

type progressMsg struct {
	filesFound     int
	filesProcessed int
}

func (m FilterMode) String() string {
	switch m {
	case FilterAll:
		return "All"
	case FilterLettersNumbers:
		return "Letters & Numbers"
	case FilterSymbols:
		return "Symbols"
	default:
		return "All"
	}
}

func (m LabelMode) String() string {
	switch m {
	case LabelCount:
		return "Count"
	case LabelPercentage:
		return "Percentage"
	default:
		return "Count"
	}
}

func (v ViewMode) String() string {
	switch v {
	case ViewCharacters:
		return "Characters"
	case ViewSequences:
		return "Sequences"
	case ViewBigrams:
		return "Bigrams"
	case ViewTrigrams:
		return "Trigrams"
	default:
		return "Characters"
	}
}
