package main

import "testing"

// A passing -race run demonstrates local instrumented execution, not
// universal race freedom or completeness of the detector.
func TestRaceSmoke(t *testing.T) {
	got := raceSmoke()
	want := 7
	if got != want {
		t.Fatalf("raceSmoke() = %d, want %d", got, want)
	}
}
