package main

import "testing"

func TestCompletion(t *testing.T) {
	// completion waits before reading and returning the worker's state.
	value, finished := completion()
	if value != 7 {
		t.Fatalf("received value mismatch: got %d", value)
	}
	if finished != 1 {
		t.Fatalf("finished value mismatch: got %d", finished)
	}
}
