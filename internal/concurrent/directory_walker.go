package concurrent

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/ogdakke/symbolista/internal/domain"
	"github.com/ogdakke/symbolista/internal/ignorer"
	"github.com/ogdakke/symbolista/internal/logger"
)

type DirectoryWalker struct {
	fileService *FileService
}

func NewDirectoryWalker(matcher *ignorer.Matcher) *DirectoryWalker {
	return &DirectoryWalker{
		fileService: NewFileService(matcher),
	}
}

func (dw *DirectoryWalker) WalkAndProcess(
	rootPath string,
	jobChan chan<- domain.FileJob,
	asciiOnly bool,
	sequenceConfig domain.SequenceConfig,
	collector *ResultCollector,
	progressCallback ProgressCallback,
	errorCallback func(error),
) {
	defer close(jobChan)

	logger.Debug("Starting directory walk", "root_path", rootPath)

	err := filepath.WalkDir(rootPath, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			if errorCallback != nil {
				errorCallback(err)
			}
			return nil
		}

		if d.IsDir() {
			return dw.handleDirectory(path, rootPath)
		}

		return dw.handleFile(path, d, jobChan, asciiOnly, sequenceConfig, collector, progressCallback)
	})

	if err != nil && errorCallback != nil {
		errorCallback(err)
	}

	logger.Debug("Directory walk completed")
}

func (dw *DirectoryWalker) handleDirectory(path, rootPath string) error {
	if err := dw.fileService.LoadGitignoreForDirectory(path); err != nil {
		logger.Debug("Error loading gitignore for directory", "path", path, "error", err)
	}

	shouldIgnore, reason := dw.fileService.ShouldIgnoreFile(path)
	if path != rootPath && shouldIgnore {
		logger.Debug(fmt.Sprintf("Skipping directory (%s)", reason), "path", path)
		return filepath.SkipDir
	}

	logger.Debug("Entering directory", "path", path)
	return nil
}

func (dw *DirectoryWalker) handleFile(
	path string,
	d os.DirEntry,
	jobChan chan<- domain.FileJob,
	asciiOnly bool,
	sequenceConfig domain.SequenceConfig,
	collector *ResultCollector,
	progressCallback ProgressCallback,
) error {
	collector.IncrementFound()

	if progressCallback != nil {
		_, _, _, _, _, filesFound, filesIgnored, _ := collector.GetResults()
		progressCallback(filesFound, filesFound-filesIgnored)
	}

	shouldIgnore, reason := dw.fileService.ShouldIgnoreFile(path)

	if shouldIgnore {
		logger.Debug(fmt.Sprintf("Skipping file (%s)", reason), "path", path)
		collector.IncrementIgnored()
		return nil
	}

	if d.Type()&os.ModeType != 0 {
		logger.Debug("Skipping special file", "path", path, "mode", d.Type().String())
		collector.IncrementIgnored()
		return nil
	}

	fileData, err := dw.fileService.ReadFile(path)
	if err != nil {
		collector.IncrementIgnored()
		return nil
	}

	logger.Trace("Discovered file", "path", path, "size", fileData.Size)

	job := domain.FileJob{
		Path:           path,
		Content:        fileData.Content,
		AsciiOnly:      asciiOnly,
		SequenceConfig: sequenceConfig,
	}

	select {
	case jobChan <- job:
	default:
		logger.Debug("Job channel full, this may indicate a bottleneck", "path", path)
		jobChan <- job
	}

	return nil
}
