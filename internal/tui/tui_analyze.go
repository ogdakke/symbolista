package tui

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/ogdakke/symbolista/internal/counter"
	"github.com/ogdakke/symbolista/internal/domain"
	"github.com/ogdakke/symbolista/internal/logger"
)

type analysisStartedMsg struct {
	progressChan chan progressMsg
	doneChan     chan analysisCompleteMsg
}

func listenForProgress(progressChan <-chan progressMsg) tea.Cmd {
	return func() tea.Msg {
		progress, ok := <-progressChan
		if !ok {
			return nil
		}
		return progress
	}
}

func listenForCompletion(doneChan <-chan analysisCompleteMsg) tea.Cmd {
	return func() tea.Msg {
		return <-doneChan
	}
}

func startAnalysis(
	directory string,
	workerCount int,
	includeDotfiles bool,
	asciiOnly bool,
	topNSeq int,
	countSeq bool,
	ignoreGlob []string,
) tea.Cmd {
	return func() tea.Msg {
		logger.Info("Starting async TUI analysis", "directory", directory)

		progressChan := make(chan progressMsg, 10)
		doneChan := make(chan analysisCompleteMsg, 1)

		go func() {
			defer close(progressChan)
			defer close(doneChan)

			progressFunc := func(filesFound, filesProcessed int) {
				select {
				case progressChan <- progressMsg{
					filesFound:     filesFound,
					filesProcessed: filesProcessed,
				}:
				default:
					// Channel full, skip update
				}
			}

			sequenceConfig := domain.SequenceConfig{
				Enabled:   countSeq,
				MinLength: 2,
				MaxLength: 3,
				Threshold: 2,
			}

			analyzer := counter.NewAnalysisService(
				workerCount,
				includeDotfiles,
				asciiOnly,
				sequenceConfig,
				progressFunc,
				topNSeq,
				ignoreGlob,
			)

			result, err := analyzer.AnalyzeDirectory(directory)

			doneChan <- analysisCompleteMsg{
				result: result,
				err:    err,
			}
		}()

		return analysisStartedMsg{
			progressChan: progressChan,
			doneChan:     doneChan,
		}
	}
}
