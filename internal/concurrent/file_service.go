package concurrent

import (
	"io"
	"os"
	"unicode/utf8"

	"github.com/ogdakke/symbolista/internal/ignorer"
	"github.com/ogdakke/symbolista/internal/logger"
)

type FileService struct {
	matcher *ignorer.Matcher
}

type FileData struct {
	Path    string
	Content []byte
	Size    int
}

func NewFileService(matcher *ignorer.Matcher) *FileService {
	return &FileService{matcher: matcher}
}

func (fs *FileService) ReadFile(path string) (*FileData, error) {
	file, err := os.Open(path)
	if err != nil {
		logger.Debug("Cannot read file", "path", path, "error", err)
		return nil, err
	}
	defer file.Close()

	content, err := io.ReadAll(file)
	if err != nil {
		logger.Debug("Cannot read file content", "path", path, "error", err)
		return nil, err
	}

	if !utf8.Valid(content) {
		logger.Debug("Skipping non-UTF8 file", "path", path)
		return nil, ErrNonUTF8File
	}

	logger.Trace("Read file successfully", "path", path, "size", len(content))

	return &FileData{
		Path:    path,
		Content: content,
		Size:    len(content),
	}, nil
}

func (fs *FileService) ShouldIgnoreFile(path string) (bool, ignorer.MatcherDecider) {
	if fs.matcher == nil {
		return false, ignorer.NoMatcher
	}
	return fs.matcher.ShouldIgnore(path)
}

func (fs *FileService) LoadGitignoreForDirectory(path string) error {
	if fs.matcher == nil {
		return nil
	}
	if err := fs.matcher.LoadGitignoreForDirectory(path); err != nil {
		logger.Debug("Error loading gitignore", "path", path, "error", err)
		return err
	}
	return nil
}
