package concurrent

import (
	"github.com/ogdakke/symbolista/internal/domain"
	"github.com/ogdakke/symbolista/internal/ignorer"
)

func DiscoverFiles(
	rootPath string,
	matcher *ignorer.Matcher,
	jobChan chan<- domain.FileJob,
	asciiOnly bool,
	sequenceConfig domain.SequenceConfig,
	collector *ResultCollector,
	progressCallback ProgressCallback,
	errorCallback func(error),
) {
	walker := NewDirectoryWalker(matcher)
	walker.WalkAndProcess(
		rootPath,
		jobChan,
		asciiOnly,
		sequenceConfig,
		collector,
		progressCallback,
		errorCallback,
	)
}
