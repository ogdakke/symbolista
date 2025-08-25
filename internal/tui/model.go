package tui

import (
	"fmt"
	"unicode"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

func isLetterOrNumber(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsDigit(r)
}

func isSymbol(r rune) bool {
	return !unicode.IsLetter(r) && !unicode.IsDigit(r)
}

func isWhitespace(r rune) bool {
	return r == ' ' || r == '\t' || r == '\n' || r == '\r' || unicode.IsSpace(r)
}

func (m Model) Init() tea.Cmd {
	if m.ready {
		return tea.EnterAltScreen
	}
	return tea.Batch(
		startAnalysis(m.directory, m.workerCount, m.includeDotfiles, m.asciiOnly, m.topNSeq, m.countSeq),
		tea.EnterAltScreen,
	)
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		if m.ready {
			m.applyFilter()
			m.updateChart()
		}
		return m, nil

	case analysisStartedMsg:

		m.progressChan = msg.progressChan
		return m, tea.Batch(
			listenForProgress(msg.progressChan),
			listenForCompletion(msg.doneChan),
		)

	case progressMsg:
		if m.loading && msg.filesFound > 0 {
			m.filesFound = msg.filesFound
			m.filesProcessed = msg.filesProcessed

			return m, listenForProgress(m.progressChan)
		}
		return m, nil

	case analysisCompleteMsg:
		m.loading = false
		if msg.err != nil {
			m.err = msg.err
			return m, nil
		}

		m.result = msg.result
		m.charCounts = msg.result.CharCounts
		m.sequenceCounts = msg.result.SequenceCounts
		m.ready = true
		m.applyFilter()
		m.updateChart()
		return m, nil

	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		case "r":
			if m.ready {
				m.loading = true
				m.ready = false
				return m, startAnalysis(m.directory, m.workerCount, m.includeDotfiles, m.asciiOnly, m.topNSeq, m.countSeq)
			}
		case "f":
			if m.ready {
				m.filterMode = (m.filterMode + 1) % 3 // this is the length of options
				m.applyFilter()
				m.updateChart()
			}
		case "w":
			if m.ready {
				m.excludeWhitespace = !m.excludeWhitespace
				m.applyFilter()
				m.updateChart()
			}
		case "left":
			if m.ready && m.scrollOffset > 0 {
				m.scrollOffset--
				m.updateChart()
			}
		case "right":
			if m.ready {
				var maxItems int
				switch m.viewMode {
				case ViewCharacters:
					maxItems = len(m.filteredCounts)
				case ViewBigrams, ViewTrigrams, ViewSequences:
					maxItems = len(m.filteredSequences)

				}
				if m.scrollOffset < maxItems-m.maxVisible {
					m.scrollOffset++
					m.updateChart()
				}
			}
		case "home":
			if m.ready {
				m.scrollOffset = 0
				m.updateChart()
			}
		case "end":
			if m.ready {
				var maxItems int
				switch m.viewMode {
				case ViewCharacters:
					maxItems = len(m.filteredCounts)
				case ViewBigrams, ViewTrigrams, ViewSequences:
					maxItems = len(m.filteredSequences)
				}
				if maxItems > m.maxVisible {
					m.scrollOffset = maxItems - m.maxVisible
					m.updateChart()
				}
			}
		case "l":
			if m.ready {
				m.labelMode = (m.labelMode + 1) % 2
				m.updateChart()
			}
		case "m":
			if m.ready && m.countSeq {
				m.viewMode = (m.viewMode + 1) % 4
				m.scrollOffset = 0 // Reset scroll when switching views
				m.applyFilter()
				m.updateChart()
			}
		}
	}

	return m, nil
}

func (m Model) View() string {
	if m.err != nil {
		return fmt.Sprintf("Error: %v\n\nPress 'q' to quit", m.err)
	}

	if m.loading {
		progressText := "Analyzing files..."
		if m.filesFound > 0 {
			progressText = fmt.Sprintf("Files found: %d, Processed: %d", m.filesFound, m.filesProcessed)
		}
		return progressText + "\n\nPress 'q' to quit"
	}

	if !m.ready {
		return "Loading...\n\nPress 'q' to quit"
	}

	title := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("14")).
		Render("Symbol Distribution")

	whitespaceStatus := "| [w]hitespace on"
	if m.excludeWhitespace {
		whitespaceStatus = " | [w]hitespace off"
	}

	// Create scroll indicator and display info based on view mode
	var scrollInfo string
	var displayInfo string

	switch m.viewMode {
	case ViewCharacters:
		if len(m.filteredCounts) > m.maxVisible {
			scrollInfo = fmt.Sprintf(" | View: %d-%d/%d", m.scrollOffset+1, min(m.scrollOffset+m.maxVisible, len(m.filteredCounts)), len(m.filteredCounts))
		}
		displayInfo = fmt.Sprintf("Directory: %s | [m]ode: %s | [f]ilter: %s%s | Showing: %d/%d chars%s | [l]abels: %s",
			m.directory, m.viewMode.String(), m.filterMode.String(), whitespaceStatus, len(m.filteredCounts), len(m.charCounts), scrollInfo, m.labelMode.String())
	default:
		if len(m.filteredSequences) > m.maxVisible {
			scrollInfo = fmt.Sprintf(" | View: %d-%d/%d", m.scrollOffset+1, min(m.scrollOffset+m.maxVisible, len(m.filteredSequences)), len(m.filteredSequences))
		}
		displayInfo = fmt.Sprintf("Directory: %s | [m]ode: %s | [f]ilter: %s%s | Showing: %d/%d sequences%s | [l]abels: %s",
			m.directory, m.viewMode.String(), m.filterMode.String(), whitespaceStatus, len(m.filteredSequences), len(m.sequenceCounts), scrollInfo, m.labelMode.String())

	}

	var fileStats string
	if m.countSeq {
		fileStats = fmt.Sprintf("Found: %d | Processed: %d | Files/dirs ignored: %d | Total chars: %d | Unique sequences: %d",
			m.result.FilesFound, m.result.FilesFound-m.result.FilesIgnored, m.result.FilesIgnored, m.result.TotalChars, m.result.UniqueSequences)
	} else {
		fileStats = fmt.Sprintf("Found: %d | Processed: %d | Files/dirs ignored: %d | Total chars: %d | Sequences not counted",
			m.result.FilesFound, m.result.FilesFound-m.result.FilesIgnored, m.result.FilesIgnored, m.result.TotalChars)

	}

	timingStats := fmt.Sprintf("Timing: Total %s | Gitignore %s | Traversal %s | Sorting %s",
		m.result.Timing.TotalDuration,
		m.result.Timing.GitignoreDuration,
		m.result.Timing.TraversalDuration,
		m.result.Timing.SortingDuration)

	info := lipgloss.NewStyle().
		Foreground(lipgloss.Color("5")).
		Render(displayInfo)

	stats := lipgloss.NewStyle().
		Foreground(lipgloss.Color("6")).
		Render(fileStats)

	timing := lipgloss.NewStyle().
		Foreground(lipgloss.Color("8")).
		Render(timingStats)

	chart := m.chart.View()

	// bordered window around the chart
	chartWindow := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("8")).
		Padding(1, 2).
		Render(chart)

	controls := lipgloss.NewStyle().
		Foreground(lipgloss.Color("6")).
		Render("Controls: 'm' view mode | 'f' char type | 'w' toggle whitespace | 'l' toggle labels | ←→ scroll | home/end | 'r' refresh | 'q' quit")

	return fmt.Sprintf("%s\n%s\n%s\n%s\n\n%s\n\n%s", title, info, stats, timing, chartWindow, controls)
}
