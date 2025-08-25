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

type MatcherDecider int

const (
	Extension MatcherDecider = iota
	Custom
	Dotfile
	Gitignore
	NoMatcher
)

func (m MatcherDecider) String() string {
	switch m {
	case Extension:
		return "file extension"
	case Custom:
		return "custom"
	case Dotfile:
		return "dotfile"
	case Gitignore:
		return "gitignore"
	case NoMatcher:
		return "no matcher"
	}
	return "invalid reason"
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

func (m *Matcher) ShouldIgnore(path string) (bool, MatcherDecider) {
	if m == nil {
		return false, NoMatcher
	}

	if m.extensionIgnorer.ShouldIgnore(path) {
		return true, Extension
	}

	if m.customIgnorer.ShouldIgnore(path) {
		return true, Custom
	}

	if !m.includeDotfiles {
		filename := filepath.Base(path)
		if strings.HasPrefix(filename, ".") && filename != "." && filename != ".." {
			logger.Trace("Ignoring dotfile", "path", path)
			return true, Dotfile
		}
	}

	return m.gitignoreMatcher.ShouldIgnore(path), Gitignore
}
