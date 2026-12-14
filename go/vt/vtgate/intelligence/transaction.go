package intelligence

import (
	"sync"
	"time"
)

type TxPhase uint8

const (
	TxBegin TxPhase = iota
	TxPrepare
	TxCommit
	TxRollback
	TxUncertain
)

type TxState struct {
	ID         string
	Phase      TxPhase
	Shards     map[string]struct{}
	Started    time.Time
	LastChange time.Time
	Failure    string
	Uncertain  bool
}
type TxLifecycle struct {
	mu     sync.Mutex
	max    int
	states map[string]*TxState
}

func NewTxLifecycle(max int) *TxLifecycle {
	if max < 1 {
		max = 1
	}
	return &TxLifecycle{max: max, states: map[string]*TxState{}}
}
func (t *TxLifecycle) Transition(id, shard string, phase TxPhase, failure string, uncertain bool) {
	t.mu.Lock()
	defer t.mu.Unlock()
	st := t.states[id]
	if st == nil {
		if len(t.states) >= t.max {
			for k := range t.states {
				delete(t.states, k)
				break
			}
		}
		st = &TxState{ID: id, Started: time.Now(), Shards: map[string]struct{}{}}
		t.states[id] = st
	}
	st.Phase = phase
	st.LastChange = time.Now()
	st.Failure = failure
	st.Uncertain = uncertain
	if shard != "" {
		st.Shards[shard] = struct{}{}
	}
}
func (t *TxLifecycle) Get(id string) (TxState, bool) {
	t.mu.Lock()
	defer t.mu.Unlock()
	st, ok := t.states[id]
	if !ok {
		return TxState{}, false
	}
	cp := *st
	cp.Shards = map[string]struct{}{}
	for k := range st.Shards {
		cp.Shards[k] = struct{}{}
	}
	return cp, true
}
