package intelligence

import (
	"context"
	"sync/atomic"
	"time"
)

// Runtime is the opt-in execution observer used by VTGate. A nil Runtime
// leaves the historical execution path untouched.
type Runtime struct {
	Mode      Mode
	Analyzer  *Analyzer
	Budget    Budget
	Tail      *Tail
	Hotspots  *Hotspot
	Scheduler *Scheduler
	Adaptive  *AdaptiveScheduler
	PlanFP    atomic.Uint64
}

func (r *Runtime) ObservePlan(root *PlanNode) {
	if r != nil && r.Mode != Disabled {
		r.PlanFP.Store(PlanFingerprint(root))
	}
}

func NewRuntime(b Budget, tailCapacity, hotspotWindow, concurrency int) *Runtime {
	return &Runtime{Mode: Observe, Analyzer: new(Analyzer), Budget: b, Tail: NewTail(tailCapacity), Hotspots: NewHotspot(hotspotWindow), Scheduler: NewScheduler(concurrency), Adaptive: NewAdaptiveScheduler(concurrency, 1, concurrency, 100*time.Millisecond)}
}

func (r *Runtime) Admit(ctx context.Context, shards, rpcs int64) (func(), error) {
	if r == nil {
		return func() {}, nil
	}
	if r.Mode == Disabled {
		return func() {}, nil
	}
	if r.Mode == Observe {
		return func() {}, nil
	}
	if err := r.Budget.Check(Cost{Shards: shards, RPCs: rpcs}); err != nil {
		return nil, err
	}
	if r.Adaptive != nil {
		weight := shards
		if weight < 1 {
			weight = 1
		}
		if err := r.Adaptive.Acquire(ctx, ShortQuery, weight); err != nil {
			return nil, err
		}
		return func() { r.Adaptive.Release(weight) }, nil
	}
	if r.Scheduler == nil {
		return func() {}, nil
	}
	if err := r.Scheduler.Acquire(ctx); err != nil {
		return nil, err
	}
	return r.Scheduler.Release, nil
}

func (r *Runtime) Observe(shards, rpcs, rows, bytes int64, elapsed time.Duration) {
	if r == nil {
		return
	}
	r.Analyzer.Observe(Cost{Shards: shards, RPCs: rpcs, ResultRows: rows, ResultBytes: bytes})
	r.Tail.Add(Span{Stage: StageMerge, Duration: elapsed})
	if r.Adaptive != nil {
		r.Adaptive.Observe(elapsed, false)
	}
}
