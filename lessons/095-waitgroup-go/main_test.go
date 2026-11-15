package main

import "testing"

func TestWaitGroupGo(t *testing.T) {
	// The computation waits before returning the shared result.
	got := waitGroupResult()
	want := 7
	if got != want {
		t.Fatalf("result = %d, want %d", got, want)
	}
}
