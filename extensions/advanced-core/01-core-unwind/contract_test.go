package corecontract

import (
	"slices"
	"testing"
)

func TestUnwindTrace(t *testing.T) {
	wantTrace := []string{
		"caller:before",
		"protected:before",
		"leaf:start",
		"leaf:defer:2",
		"leaf:defer:1",
		"protected:after",
		"protected:recover:nil",
		"caller:after",
	}
	var wantRecovered any = nil

	var trace []string
	var recovered any
	caller(&trace, &recovered)

	if !slices.Equal(trace, wantTrace) {
		t.Errorf("trace = %q (length %d), want %q (length %d)", trace, len(trace), wantTrace, len(wantTrace))
	}
	if recovered != wantRecovered {
		t.Errorf("recovered = %#v, want %#v", recovered, wantRecovered)
	}
}
