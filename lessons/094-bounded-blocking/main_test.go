package main

import "testing"

func TestRendezvous(t *testing.T) {
	// The command's 2s test timeout bounds blocking, not a scheduling claim.
	got := rendezvous()
	want := 7
	if got != want {
		t.Fatalf("rendezvous() = %d, want %d", got, want)
	}
}
