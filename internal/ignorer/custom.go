package ignorer

import (
	"path/filepath"

	"github.com/bmatcuk/doublestar/v4"
	"github.com/ogdakke/symbolista/internal/logger"
)

type CustomIgnorer struct {
	patterns []string
}

func NewCustomIgnorer(patterns []string) *CustomIgnorer {
	return &CustomIgnorer{
		patterns: patterns,
	}
}

func (c *CustomIgnorer) ShouldIgnore(path string) bool {
	if c == nil || len(c.patterns) == 0 {
		return false
	}

	normalizedPath := filepath.ToSlash(path)
	basename := filepath.Base(path)

	for _, pattern := range c.patterns {
		// Try matching against full path
		matched, err := doublestar.Match(pattern, normalizedPath)
		if err != nil {
			logger.Error("Invalid ignore pattern", "pattern", pattern, "error", err)
			continue
		}

		if matched {
			logger.Trace("Custom ignore pattern matched (full path)", "pattern", pattern, "path", path)
			return true
		}

		// Try matching against just the basename for simpler patterns like *.log
		matched, err = doublestar.Match(pattern, basename)
		if err != nil {
			continue
		}

		if matched {
			logger.Trace("Custom ignore pattern matched (basename)", "pattern", pattern, "path", path)
			return true
		}
	}

	return false
}
