package intelligence

import (
	"context"
	"github.com/stretchr/testify/require"
	"testing"
	"time"
)

func TestAnalyzerAndBudget(t *testing.T) {
	a := new(Analyzer)
	a.Plan(Cost{Shards: 2, RPCs: 4})
	a.Observe(Cost{Shards: 2, RPCs: 5, Retries: 1, ResultRows: 3})
	p, x := a.Snapshot()
	require.Equal(t, int64(4), p.RPCs)
	require.Equal(t, int64(5), x.RPCs)
	require.ErrorIs(t, (Budget{MaxRPCs: 4}).Check(x), ErrBudgetExceeded)
	require.NoError(t, (Budget{MaxRPCs: 4, DryRun: true}).Check(x))
}

func TestTailBoundedAndSchedulerCancellation(t *testing.T) {
	tail := NewTail(2)
	tail.Add(Span{Stage: StagePlan})
	tail.Add(Span{Stage: StageRPC})
	tail.Add(Span{Stage: StageMerge})
	require.Len(t, tail.Snapshot(), 2)
	s := NewScheduler(1)
	require.NoError(t, s.Acquire(t.Context()))
	defer s.Release()
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Millisecond)
	defer cancel()
	require.Error(t, s.Acquire(ctx))
}

func TestHotspotTxAndPlan(t *testing.T) {
	h := NewHotspot(10)
	for i := 0; i < 5; i++ {
		h.Record("a")
	}
	h.Record("b")
	require.Equal(t, "a", h.TopK(1)[0])
	tx := NewTxTracker(1)
	tx.Add(TxEvent{TxID: "x", Uncertain: true})
	require.True(t, tx.Snapshot()[0].Uncertain)
	require.True(t, ComparePlan(1, 2, "0", "1").RoutingChanged)
	require.NotEqual(t, Fingerprint("select 1"), Fingerprint("select 2"))
}

func TestHistogramQuantilesBounded(t *testing.T) {
	h := NewHistogram(4)
	for i := 1; i <= 10; i++ {
		h.Observe(time.Duration(i) * time.Millisecond)
	}
	p50, p95, p99 := h.Quantiles()
	require.Equal(t, 8*time.Millisecond, p50)
	require.Equal(t, 10*time.Millisecond, p95)
	require.Equal(t, 10*time.Millisecond, p99)
}

func TestAdaptiveAndTransactionAndPlan(t *testing.T) {
	s := NewAdaptiveScheduler(2, 1, 3, time.Millisecond)
	require.NoError(t, s.Acquire(t.Context(), ShortQuery, 1))
	s.Release(1)
	s.Observe(time.Millisecond, false)
	l, _, _, _ := s.Snapshot()
	require.GreaterOrEqual(t, l, int64(1))
	tx := NewTxLifecycle(2)
	tx.Transition("t", "-80", TxBegin, "", false)
	tx.Transition("t", "-80", TxPrepare, "", false)
	got, ok := tx.Get("t")
	require.True(t, ok)
	require.Equal(t, TxPrepare, got.Phase)
	a := &PlanNode{Operator: "Route", Route: "single", Children: []*PlanNode{{Operator: "Table", Route: "single"}}}
	b := &PlanNode{Operator: "Route", Route: "scatter", Children: []*PlanNode{{Operator: "Table", Route: "scatter"}}}
	require.NotEqual(t, PlanFingerprint(a), PlanFingerprint(b))
	require.True(t, PlanRoutingRegression(a, b))
}
