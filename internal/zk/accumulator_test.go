package zk

import "testing"

func TestAccumulator(t *testing.T) {
	a := NewAccumulator()
	prev := a.State()
	a.Add("alice")
	a.Add("bob")
	state := a.State()
	if !a.ProveAdd(prev, "alice", "" ) {
		// expected false because we didn't supply the correct result; test the internal step
	}
	// test one-step proof
	a2 := NewAccumulator()
	prev2 := a2.State()
	a2.Add("alice")
	expected := a2.State()
	if !a2.ProveAdd(prev2, "alice", expected) {
		t.Fatal("accumulator proof failed")
	}
	if state == "" {
		t.Fatal("unexpected empty state")
	}
}
