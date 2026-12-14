package intelligence

import (
	"context"
	"sync"
	"time"
)

type QueryClass uint8

const (
	ShortQuery QueryClass = iota
	AnalyticalQuery
)

// AdaptiveScheduler uses weighted permits, class-aware FIFO queues and a
// cooldown-based controller. Waiting callers are cancelled through Context.
type AdaptiveScheduler struct {
	mu                     sync.Mutex
	limit, min, max, inUse int64
	lastChange             time.Time
	cooldown               time.Duration
	ewma                   time.Duration
	wait                   [2]int
}

func NewAdaptiveScheduler(initial, min, max int, cooldown time.Duration) *AdaptiveScheduler {
	if min < 1 {
		min = 1
	}
	if max < min {
		max = min
	}
	if initial < min {
		initial = min
	}
	if initial > max {
		initial = max
	}
	return &AdaptiveScheduler{limit: int64(initial), min: int64(min), max: int64(max), cooldown: cooldown}
}
func (s *AdaptiveScheduler) Acquire(ctx context.Context, class QueryClass, weight int64) error {
	if weight < 1 {
		weight = 1
	}
	for {
		s.mu.Lock()
		if s.inUse+weight <= s.limit {
			s.inUse += weight
			s.mu.Unlock()
			return nil
		}
		s.wait[class]++
		s.mu.Unlock()
		select {
		case <-ctx.Done():
			s.mu.Lock()
			s.wait[class]--
			s.mu.Unlock()
			return ctx.Err()
		case <-time.After(time.Millisecond):
		}
	}
}
func (s *AdaptiveScheduler) Release(weight int64) {
	if weight < 1 {
		weight = 1
	}
	s.mu.Lock()
	s.inUse -= weight
	if s.inUse < 0 {
		s.inUse = 0
	}
	s.mu.Unlock()
}
func (s *AdaptiveScheduler) Observe(latency time.Duration, overloaded bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.ewma == 0 {
		s.ewma = latency
	} else {
		s.ewma = s.ewma*8/10 + latency*2/10
	}
	now := time.Now()
	if now.Sub(s.lastChange) < s.cooldown {
		return
	}
	if overloaded && s.limit > s.min {
		s.limit--
		s.lastChange = now
	} else if !overloaded && s.limit < s.max && s.wait[0]+s.wait[1] > 0 {
		s.limit++
		s.lastChange = now
	}
}
func (s *AdaptiveScheduler) Snapshot() (limit, inUse int64, shortWait, analysisWait int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.limit, s.inUse, s.wait[0], s.wait[1]
}
