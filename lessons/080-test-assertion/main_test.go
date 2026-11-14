package main

import "testing"

// The harness supplies *testing.T; its methods report failure without printed-output matching.
// -count=1 forces execution; default go test vet checks can reject static mistakes first.
func TestDouble(t *testing.T) {
	got := double(2)
	want := 4
	if got != want {
		// Fatalf marks the test failed and stops this test's goroutine.
		t.Fatalf("got %d, want %d", got, want)
	}
}
