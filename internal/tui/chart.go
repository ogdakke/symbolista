package tui

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/NimbleMarkets/ntcharts/barchart"
	"github.com/charmbracelet/lipgloss"
)

func (m *Model) updateChart() {
	if !m.ready {
		return
	}

	// Check if we have data for the current view mode
	var dataLen int
	switch m.viewMode {
	case ViewCharacters:
		dataLen = len(m.filteredCounts)
	case ViewBigrams, ViewTrigrams, ViewSequences:
		dataLen = len(m.filteredSequences)
	}

	if dataLen == 0 {
		return
	}

	// Account for border (2 chars) and padding (4 chars: 2 left + 2 right) and some margin
	chartWidth := m.width - 7
	chartHeight := m.height - 10

	if chartWidth < 30 {
		chartWidth = 30
	}
	if chartHeight < 10 {
		chartHeight = 10
	}

	m.chart = barchart.New(chartWidth, chartHeight)

	// Calculate how many items can fit based on average label width
	estimatedLabelWidth := 14
	m.maxVisible = min(chartWidth/estimatedLabelWidth, dataLen, 25)

	// Ensure scroll offset is within bounds
	if m.scrollOffset < 0 {
		m.scrollOffset = 0
	}
	maxScrollOffset := max(0, dataLen-m.maxVisible)
	if m.scrollOffset > maxScrollOffset {
		m.scrollOffset = maxScrollOffset
	}

	var barData []barchart.BarData
	colors := []string{"10", "9", "11", "14", "13", "12", "6", "5", "4", "3", "2", "1"}

	// Calculate visible range
	startIndex := m.scrollOffset
	endIndex := min(startIndex+m.maxVisible, dataLen)

	// TODO do some of this work at startup instead of on every update
	switch m.viewMode {
	case ViewCharacters:
		for i := startIndex; i < endIndex; i++ {
			char := m.filteredCounts[i]
			displayChar := char.Char

			switch char.Char {
			case " ":
				displayChar = "⎵"
			case "\t":
				displayChar = "⇥"
			case "\n":
				displayChar = "↵"
			case "\r":
				displayChar = "⏎"
			}

			// Use original index for color consistency across scrolling
			color := colors[i%len(colors)]

			// Format the value based on label mode
			var valueStr string
			switch m.labelMode {
			case LabelCount:
				if char.Count >= 1000000 {
					valueStr = fmt.Sprintf("%.1fM", float64(char.Count)/1000000)
				} else if char.Count >= 1000 {
					valueStr = fmt.Sprintf("%.1fk", float64(char.Count)/1000)
				} else {
					valueStr = strconv.Itoa(char.Count)
				}
			case LabelPercentage:
				valueStr = fmt.Sprintf("%.1f%%", char.Percentage)
			}

			labelWithCount := fmt.Sprintf("%s:%s", displayChar, valueStr)

			barData = append(barData, barchart.BarData{
				Label: labelWithCount,
				Values: []barchart.BarValue{
					{Name: strconv.Itoa(char.Count), Value: float64(char.Count), Style: lipgloss.NewStyle().Foreground(lipgloss.Color(color))},
				},
			})
		}

	case ViewSequences, ViewBigrams, ViewTrigrams:
		for i := startIndex; i < endIndex; i++ {
			seq := m.filteredSequences[i]
			displaySeq := seq.Sequence

			// Replace whitespace characters with unicode symbols
			displaySeq = strings.ReplaceAll(displaySeq, "\n", "↵")
			displaySeq = strings.ReplaceAll(displaySeq, " ", "⎵")
			displaySeq = strings.ReplaceAll(displaySeq, "\t", "⇥")
			displaySeq = strings.ReplaceAll(displaySeq, "\r", "⏎")

			// Use original index for color consistency across scrolling
			color := colors[i%len(colors)]

			// Format the value based on label mode
			var valueStr string
			switch m.labelMode {
			case LabelCount:
				if seq.Count >= 1000000 {
					valueStr = fmt.Sprintf("%.1fM", float64(seq.Count)/1000000)
				} else if seq.Count >= 1000 {
					valueStr = fmt.Sprintf("%.1fk", float64(seq.Count)/1000)
				} else {
					valueStr = strconv.Itoa(seq.Count)
				}
			case LabelPercentage:
				valueStr = fmt.Sprintf("%.1f%%", seq.Percentage)
			}

			labelWithCount := fmt.Sprintf("%s:%s", displaySeq, valueStr)

			barData = append(barData, barchart.BarData{
				Label: labelWithCount,
				Values: []barchart.BarValue{
					{Name: strconv.Itoa(seq.Count), Value: float64(seq.Count), Style: lipgloss.NewStyle().Foreground(lipgloss.Color(color))},
				},
			})
		}
	}

	m.chart.PushAll(barData)
	m.chart.Draw()
}
