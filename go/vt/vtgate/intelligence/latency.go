package intelligence

import (
	"sort"
	"sync"
	"time"
)

// Histogram is a bounded exact-sample reservoir for low-cardinality latency
// diagnostics. It never retains more than cap samples.
type Histogram struct {
	mu      sync.Mutex
	cap     int
	samples []time.Duration
}

func NewHistogram(capacity int) *Histogram {
	if capacity < 1 {
		capacity = 1
	}
	return &Histogram{cap: capacity}
}
func (h *Histogram) Observe(d time.Duration) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if len(h.samples) == h.cap {
		copy(h.samples, h.samples[1:])
		h.samples = h.samples[:h.cap-1]
	}
	h.samples = append(h.samples, d)
}
func (h *Histogram) Quantiles() (p50, p95, p99 time.Duration) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if len(h.samples) == 0 {
		return
	}
	s := append([]time.Duration(nil), h.samples...)
	sort.Slice(s, func(i, j int) bool { return s[i] < s[j] })
	pick := func(q int) time.Duration {
		n := (len(s)*q+99)/100 - 1
		if n < 0 {
			n = 0
		}
		if n >= len(s) {
			n = len(s) - 1
		}
		return s[n]
	}
	return pick(50), pick(95), pick(99)
}
