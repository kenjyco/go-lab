package main

import "testing"

func TestCounterRace(t *testing.T) {
	// The test discards the count. With -race, the detector checks the concurrent accesses.
	runCounter()
}
