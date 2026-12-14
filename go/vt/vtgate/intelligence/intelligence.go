// Package intelligence provides bounded, opt-in query governance primitives.
// It deliberately contains no SQL text or bind variables and is safe to attach
// to a VTGate execution observer.
package intelligence

import (
	"context"
	"errors"
	"hash/fnv"
	"sort"
	"sync"
	"time"
)

var ErrBudgetExceeded = errors.New("distributed query budget exceeded")

type Cost struct{ Shards, RPCs, Retries, ResultRows, ResultBytes int64 }
type Budget struct {
	MaxShards, MaxRPCs, MaxRetries, MaxRows, MaxBytes int64
	DryRun                                            bool
}

func (b Budget) Check(c Cost) error {
	if b.MaxShards > 0 && c.Shards > b.MaxShards || b.MaxRPCs > 0 && c.RPCs > b.MaxRPCs || b.MaxRetries > 0 && c.Retries > b.MaxRetries || b.MaxRows > 0 && c.ResultRows > b.MaxRows || b.MaxBytes > 0 && c.ResultBytes > b.MaxBytes {
		if b.DryRun {
			return nil
		}
		return ErrBudgetExceeded
	}
	return nil
}

type Analyzer struct {
	mu              sync.Mutex
	planned, actual Cost
}

func (a *Analyzer) Plan(c Cost) { a.mu.Lock(); a.planned = c; a.mu.Unlock() }
func (a *Analyzer) Observe(c Cost) {
	a.mu.Lock()
	a.actual.Shards += c.Shards
	a.actual.RPCs += c.RPCs
	a.actual.Retries += c.Retries
	a.actual.ResultRows += c.ResultRows
	a.actual.ResultBytes += c.ResultBytes
	a.mu.Unlock()
}
func (a *Analyzer) Snapshot() (Cost, Cost) {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.planned, a.actual
}

type Stage string

const (
	StagePlan  Stage = "plan"
	StageRoute Stage = "route"
	StageRPC   Stage = "rpc"
	StageShard Stage = "shard"
	StageRetry Stage = "retry"
	StageMerge Stage = "merge"
)

type Span struct {
	Stage    Stage
	Shard    string
	Duration time.Duration
}
type Tail struct {
	mu    sync.Mutex
	cap   int
	spans []Span
}

func NewTail(capacity int) *Tail {
	if capacity < 1 {
		capacity = 1
	}
	return &Tail{cap: capacity}
}
func (t *Tail) Add(s Span) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if len(t.spans) == t.cap {
		copy(t.spans, t.spans[1:])
		t.spans = t.spans[:t.cap-1]
	}
	t.spans = append(t.spans, s)
}
func (t *Tail) Snapshot() []Span {
	t.mu.Lock()
	defer t.mu.Unlock()
	return append([]Span(nil), t.spans...)
}

type Hotspot struct {
	mu     sync.Mutex
	window int
	counts map[string]int64
	ewma   map[string]float64
	total  int64
}

func NewHotspot(window int) *Hotspot {
	if window < 1 {
		window = 1
	}
	return &Hotspot{window: window, counts: map[string]int64{}, ewma: map[string]float64{}}
}
func (h *Hotspot) Record(shard string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.counts[shard]++
	h.total++
	h.ewma[shard] = .8*h.ewma[shard] + .2
	if h.total > int64(h.window) {
		for k := range h.counts {
			h.counts[k] = h.counts[k] * int64(h.window) / h.total
		}
		h.total = int64(h.window)
	}
}
func (h *Hotspot) TopK(k int) []string {
	h.mu.Lock()
	defer h.mu.Unlock()
	keys := make([]string, 0, len(h.counts))
	for x := range h.counts {
		keys = append(keys, x)
	}
	sort.Slice(keys, func(i, j int) bool { return h.counts[keys[i]] > h.counts[keys[j]] })
	if k > len(keys) {
		k = len(keys)
	}
	return keys[:k]
}

type Scheduler struct{ sem chan struct{} }

func NewScheduler(concurrency int) *Scheduler {
	if concurrency < 1 {
		concurrency = 1
	}
	return &Scheduler{sem: make(chan struct{}, concurrency)}
}
func (s *Scheduler) Acquire(ctx context.Context) error {
	select {
	case s.sem <- struct{}{}:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
func (s *Scheduler) Release() {
	select {
	case <-s.sem:
	default:
	}
}

type TxEvent struct {
	TxID, Shard, Phase, Failure string
	Duration                    time.Duration
	Uncertain                   bool
}
type TxTracker struct {
	mu     sync.Mutex
	max    int
	events []TxEvent
}

func NewTxTracker(max int) *TxTracker {
	if max < 1 {
		max = 1
	}
	return &TxTracker{max: max}
}
func (t *TxTracker) Add(e TxEvent) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if len(t.events) == t.max {
		copy(t.events, t.events[1:])
		t.events = t.events[:t.max-1]
	}
	t.events = append(t.events, e)
}
func (t *TxTracker) Snapshot() []TxEvent {
	t.mu.Lock()
	defer t.mu.Unlock()
	return append([]TxEvent(nil), t.events...)
}

func Fingerprint(sql string) uint64 { h := fnv.New64a(); _, _ = h.Write([]byte(sql)); return h.Sum64() }

type PlanDiff struct{ FingerprintChanged, RoutingChanged, OperatorChanged bool }

func ComparePlan(oldFP, newFP uint64, oldRoute, newRoute string) PlanDiff {
	return PlanDiff{FingerprintChanged: oldFP != newFP, RoutingChanged: oldRoute != newRoute, OperatorChanged: oldFP != newFP}
}
