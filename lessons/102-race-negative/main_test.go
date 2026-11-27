package main

import "testing"

func TestCounterRace(t *testing.T) {
	// This test exercises concurrent updates under the race detector. The detector inspects memory accesses independently of the final count.
	runCounter()
}
