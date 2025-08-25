package ignorer

import (
	"path/filepath"
	"strings"

	"github.com/ogdakke/symbolista/internal/logger"
)

type Matcher struct {
	gitignoreMatcher *GitignoreMatcher
	extensionIgnorer *ExtensionIgnorer
	customIgnorer    *CustomIgnorer
	includeDotfiles  bool
}

func NewMatcher(basePath string, includeDotfiles bool, ignoreGlob []string) (*Matcher, error) {
	gitignoreMatcher, err := NewGitignoreMatcher(basePath)
	if err != nil {
		return nil, err
	}

	extensionIgnorer := NewExtensionIgnorer()
	customIgnorer := NewCustomIgnorer(ignoreGlob)

	matcher := &Matcher{
		gitignoreMatcher: gitignoreMatcher,
		extensionIgnorer: extensionIgnorer,
		customIgnorer:    customIgnorer,
		includeDotfiles:  includeDotfiles,
	}

	return matcher, nil
}

func (m *Matcher) LoadGitignoreForDirectory(dirPath string) error {
	return m.gitignoreMatcher.LoadGitignoreForDirectory(dirPath)
}

func (m *Matcher) ShouldIgnore(path string) bool {
	if m == nil {
		return false
	}

	if m.extensionIgnorer.ShouldIgnore(path) {
		return true
	}

	if m.customIgnorer.ShouldIgnore(path) {
		return true
	}

	if !m.includeDotfiles {
		filename := filepath.Base(path)
		if strings.HasPrefix(filename, ".") && filename != "." && filename != ".." {
			logger.Trace("Ignoring dotfile", "path", path)
			return true
		}
	}

	return m.gitignoreMatcher.ShouldIgnore(path)
}
