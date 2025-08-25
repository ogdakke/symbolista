package tui

import (
	"sort"

	"github.com/ogdakke/symbolista/internal/domain"
)

func (m *Model) applyFilter() {
	m.filteredCounts = m.filteredCounts[:0]
	m.filteredSequences = m.filteredSequences[:0]

	// Filter characters
	for _, charCount := range m.charCounts {
		if len(charCount.Char) == 0 {
			continue
		}

		r := []rune(charCount.Char)[0]

		if m.excludeWhitespace && isWhitespace(r) {
			continue
		}

		switch m.filterMode {
		case FilterAll:
			m.filteredCounts = append(m.filteredCounts, charCount)
		case FilterLettersNumbers:
			if isLetterOrNumber(r) {
				m.filteredCounts = append(m.filteredCounts, charCount)
			}
		case FilterSymbols:
			if isSymbol(r) {
				m.filteredCounts = append(m.filteredCounts, charCount)
			}
		}
	}

	// Filter sequences (apply basic filtering and view mode filtering together)
	if m.countSeq {
		for _, seqCount := range m.sequenceCounts {
			includeSequence := true

			// Apply whitespace filtering
			if m.excludeWhitespace {
				allWhitespace := true
				for _, r := range seqCount.Sequence {
					if !isWhitespace(r) {
						allWhitespace = false
						break
					}
				}
				if allWhitespace {
					includeSequence = false
				}
			}

			if includeSequence {
				switch m.viewMode {
				case ViewBigrams:
					if !m.viewMode.FilterBigrams(seqCount) {
						includeSequence = false
					}
				case ViewTrigrams:
					if !m.viewMode.FilterTrigrams(seqCount) {
						includeSequence = false
					}
				}
			}

			if includeSequence {
				switch m.filterMode {
				case FilterAll:
					m.filteredSequences = append(m.filteredSequences, seqCount)
				case FilterLettersNumbers:
					hasLetterNumber := false
					for _, r := range seqCount.Sequence {
						if isLetterOrNumber(r) {
							hasLetterNumber = true
							break
						}
					}
					if hasLetterNumber {
						m.filteredSequences = append(m.filteredSequences, seqCount)
					}
				case FilterSymbols:
					hasSymbol := false
					for _, r := range seqCount.Sequence {
						if isSymbol(r) {
							hasSymbol = true
							break
						}
					}
					if hasSymbol {
						m.filteredSequences = append(m.filteredSequences, seqCount)
					}
				}
			}
		}
	}

	sort.Sort(m.filteredCounts)
	sort.Sort(m.filteredSequences)

	m.scrollOffset = 0
}

func (m ViewMode) FilterBigrams(seq domain.SequenceCount) bool {
	return len(seq.Sequence) == 2
}

func (m ViewMode) FilterTrigrams(seq domain.SequenceCount) bool {
	return len(seq.Sequence) == 3
}
