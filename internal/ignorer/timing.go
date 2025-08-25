package ignorer

import (
	"sync/atomic"
	"time"

	"github.com/ogdakke/symbolista/internal/logger"
)

type TimingMatcher struct {
	*Matcher
	loadTime  int64 // nanoseconds, atomic
	matchTime int64 // nanoseconds, atomic
}

func NewMatcherWithTiming(basePath string, includeDotfiles bool, ignoreGlob []string) (*TimingMatcher, error) {
	loadStart := time.Now()
	matcher, err := NewMatcher(basePath, includeDotfiles, ignoreGlob)
	loadDuration := time.Since(loadStart)

	if err != nil {
		return nil, err
	}

	tm := &TimingMatcher{
		Matcher: matcher,
	}
	atomic.AddInt64(&tm.loadTime, int64(loadDuration))

	logger.Debug("Timing matcher created", "initial_load_duration", loadDuration)
	return tm, nil
}

func (tm *TimingMatcher) GetLoadTime() time.Duration {
	if tm == nil {
		return 0
	}
	return time.Duration(atomic.LoadInt64(&tm.loadTime))
}

func (tm *TimingMatcher) GetMatchTime() time.Duration {
	if tm == nil {
		return 0
	}
	return time.Duration(atomic.LoadInt64(&tm.matchTime))
}

func (tm *TimingMatcher) GetTotalTime() time.Duration {
	if tm == nil {
		return 0
	}
	return tm.GetLoadTime() + tm.GetMatchTime()
}
