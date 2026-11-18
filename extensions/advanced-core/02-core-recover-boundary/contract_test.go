package corecontract

import (
	"slices"
	"testing"
)

func TestRecoverBoundary(t *testing.T) {
	wantEvents := []string{
		"worker:panic",
		"inner:probe",
		"outer:nil",
		"joined",
	}
	var wantInner any = "probe"
	var wantOuter any = nil

	got := recoverBoundary()
	if !slices.Equal(got.events, wantEvents) {
		t.Errorf("event trace = %q; want %q", got.events, wantEvents)
	}
	if got.inner != wantInner {
		t.Errorf("inner recovery = %#v; want %#v", got.inner, wantInner)
	}
	if got.outer != wantOuter {
		t.Errorf("outer recovery = %#v; want %#v", got.outer, wantOuter)
	}
}
