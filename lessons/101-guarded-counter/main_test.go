package main

import "testing"

func TestGuardedCounter(t *testing.T) {
	want := 2 * perWorker
	if got := guardedCounter(); got != want {
		t.Fatalf("count = %d, want %d", got, want)
	}
}
