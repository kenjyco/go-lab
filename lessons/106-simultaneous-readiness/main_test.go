package main

import "testing"

func TestReadySet(t *testing.T) {
	sendWasNil, drained := readySet()
	if sendWasNil {
		if len(drained) != 0 {
			t.Fatalf("nil send operand: unexpected drained values %v", drained)
		}
		return
	}

	// A single observation must belong to the legal set, not exhibit both outcomes.
	if len(drained) == 0 {
		return
	}
	if len(drained) != 1 || drained[0] != 7 {
		t.Fatalf("ready send operand: unexpected drained values %v", drained)
	}
}
