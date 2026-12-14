package intelligence

import (
	"context"
	"testing"
	"time"
)

func BenchmarkAdaptiveAdmission(b *testing.B) {
	s := NewAdaptiveScheduler(16, 1, 32, time.Millisecond)
	ctx := context.Background()
	b.ReportAllocs()
	b.RunParallel(func(p *testing.PB) {
		for p.Next() {
			if s.Acquire(ctx, ShortQuery, 1) == nil {
				s.Release(1)
			}
		}
	})
}
func BenchmarkPlanFingerprint(b *testing.B) {
	n := &PlanNode{Operator: "Route", Route: "scatter", Children: []*PlanNode{{Operator: "Aggregate", Children: []*PlanNode{{Operator: "Table"}}}}}
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		_ = PlanFingerprint(n)
	}
}
func BenchmarkTxTransition(b *testing.B) {
	t := NewTxLifecycle(4096)
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		t.Transition("tx", "-80", TxPrepare, "", false)
	}
}
