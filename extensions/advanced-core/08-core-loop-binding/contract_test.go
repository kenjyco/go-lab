package corecontract

import (
	"slices"
	"testing"
)

func TestLoopBindings(t *testing.T) {
	want := []int{2, 5}
	got := loopBindings()
	if !slices.Equal(got, want) {
		t.Errorf("loopBindings() = %v, want %v", got, want)
	}
}
