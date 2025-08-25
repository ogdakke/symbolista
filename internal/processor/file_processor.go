package processor

import (
	"strings"
	"unicode"

	"github.com/ogdakke/symbolista/internal/domain"
)

type FileProcessor struct{}

func NewFileProcessor() *FileProcessor {
	return &FileProcessor{}
}

func (fp *FileProcessor) ProcessFileContent(job domain.FileJob) domain.CharCountResult {
	charMap := make(map[rune]int)
	charCount := 0

	content := strings.ToLower(string(job.Content))
	n := len(content)

	sequenceMap2 := make(map[uint16]uint32, n)
	sequenceMap3 := make(map[uint32]uint32, n)

	var b0, b1, b2 byte
	for i := 0; i < len(content); i++ {
		b2 = content[i]

		if (!unicode.IsGraphic(rune(b2)) && !unicode.IsSpace(rune(b2))) ||
			(job.AsciiOnly && b2 > 127) {
			continue
		}

		charMap[rune(b2)]++
		charCount++

		if job.SequenceConfig.Enabled {
			if i >= 1 {
				k2 := uint16(b1)<<8 | uint16(b2)
				sequenceMap2[k2]++
			}
			if i >= 2 {
				k3 := uint32(b0)<<16 | uint32(b1)<<8 | uint32(b2)
				sequenceMap3[k3]++
			}
		}

		b0, b1 = b1, b2
	}

	return domain.CharCountResult{
		CharMap:      charMap,
		SequenceMap2: sequenceMap2,
		SequenceMap3: sequenceMap3,
		FileCount:    1,
		CharCount:    charCount,
	}
}
