package main

import "testing"

func TestCounterRace(t *testing.T) {
	// The controlled unguarded case has no specified numeric result.
	// A real -race diagnostic, not a count mismatch, is its failure oracle.
	// One silent run cannot prove race freedom or establish the negative case.
	runCounter()
}
