package main

import "testing"

func TestRendezvous(t *testing.T) {
	got := rendezvous()
	want := 7
	if got != want {
		t.Fatalf("rendezvous() = %d, want %d", got, want)
	}
}
