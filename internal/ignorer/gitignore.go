package ignorer

import (
	"bufio"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/bmatcuk/doublestar/v4"
	"github.com/ogdakke/symbolista/internal/logger"
)

type GitignoreMatcher struct {
	patterns []string
	basePath string
	// Stack of gitignore matchers for nested directories
	matchers map[string][]string
}

func NewGitignoreMatcher(basePath string) (*GitignoreMatcher, error) {
	matcher := &GitignoreMatcher{
		basePath: basePath,
		matchers: make(map[string][]string),
	}

	if err := matcher.loadGitignoreForDir(basePath); err != nil {
		return nil, err
	}

	return matcher, nil
}

func (m *GitignoreMatcher) loadGitignoreForDir(dirPath string) error {
	gitignorePath := filepath.Join(dirPath, ".gitignore")
	if _, err := os.Stat(gitignorePath); os.IsNotExist(err) {
		logger.Trace("No .gitignore found", "path", gitignorePath)
		return nil
	}

	logger.Debug("Loading .gitignore", "path", gitignorePath)
	file, err := os.Open(gitignorePath)
	if err != nil {
		logger.Error("Cannot open .gitignore", "path", gitignorePath, "error", err)
		return err
	}
	defer file.Close()

	var patterns []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line != "" && !strings.HasPrefix(line, "#") {
			patterns = append(patterns, line)
			logger.Debug("Added gitignore pattern", "pattern", line, "dir", dirPath)
		}
	}

	if len(patterns) > 0 {
		m.matchers[dirPath] = patterns
		if dirPath == m.basePath {
			m.patterns = patterns
		}
		logger.Info("Gitignore patterns loaded", "patterns", len(patterns), "dir", dirPath)
	}

	return scanner.Err()
}

func (m *GitignoreMatcher) LoadGitignoreForDirectory(dirPath string) error {
	return m.loadGitignoreForDir(dirPath)
}

func (m *GitignoreMatcher) ShouldIgnore(path string) bool {
	if m == nil {
		return false
	}

	start := time.Now()

	currentDir := filepath.Dir(path)
	for {
		relDir, err := filepath.Rel(m.basePath, currentDir)
		if err != nil || strings.HasPrefix(relDir, "..") {
			break
		}

		// Try multiple path variations to handle different path formats
		var patterns []string
		var exists bool
		possibleKeys := []string{
			currentDir,
			filepath.Clean(currentDir),
			"./" + currentDir,
			"./" + filepath.Clean(currentDir),
			currentDir + "/",
			filepath.Clean(currentDir) + "/",
			"./" + currentDir + "/",
			"./" + filepath.Clean(currentDir) + "/",
		}

		for _, key := range possibleKeys {
			if patterns, exists = m.matchers[key]; exists {
				break
			}
		}

		if exists {
			// Get relative path from this directory's perspective
			relPath, err := filepath.Rel(currentDir, path)
			if err != nil {
				logger.Debug("Cannot get relative path", "base", currentDir, "path", path, "error", err)
			} else {
				relPath = filepath.ToSlash(relPath)

				for _, pattern := range patterns {
					if m.matchesPattern(relPath, pattern) {
						duration := time.Since(start)
						logger.Debug("File matched gitignore pattern", "path", relPath, "pattern", pattern, "gitignore_dir", currentDir, "match_duration", duration)
						return true
					}
				}
			}
		}

		parentDir := filepath.Dir(currentDir)
		if parentDir == currentDir || parentDir == "." {
			break
		}
		currentDir = parentDir
	}

	duration := time.Since(start)
	if duration > time.Microsecond*100 {
		logger.Trace("Gitignore pattern matching completed", "path", path, "duration", duration)
	}

	return false
}

func (m *GitignoreMatcher) matchesPattern(relPath, pattern string) bool {
	if strings.HasSuffix(pattern, "/") {
		dirPattern := strings.TrimSuffix(pattern, "/")

		if relPath == dirPattern {
			return true
		}

		if strings.HasPrefix(relPath, dirPattern+"/") {
			return true
		}

		parts := strings.Split(relPath, "/")
		for i := range parts {
			dirPath := strings.Join(parts[:i+1], "/")
			if dirPath == dirPattern {
				return true
			}
		}
	}

	matched, err := doublestar.Match(pattern, relPath)
	if err != nil {
		logger.Error("Invalid gitignore pattern", "pattern", pattern, "error", err)
		return false
	}
	if matched {
		return true
	}

	basename := filepath.Base(relPath)
	matched, err = doublestar.Match(pattern, basename)
	if err != nil {
		return false
	}
	if matched {
		return true
	}

	parts := strings.Split(relPath, "/")
	for i := range parts {
		dirPath := strings.Join(parts[:i+1], "/")
		matched, err = doublestar.Match(pattern, dirPath)
		if err != nil {
			continue
		}
		if matched {
			return true
		}
	}

	return false
}
