package search

import (
	"slices"
	"testing"
)

func TestIndexContract(t *testing.T) {
	cases := []struct {
		name   string
		values []int
		target int
		want   int
	}{
		{"nil", nil, 4, -1},
		{"empty", []int{}, 4, -1},
		{"absent", []int{4, 7, 4}, 8, -1},
		{"ordinary", []int{4, 7, 9}, 7, 1},
		{"duplicate", []int{4, 7, 4}, 4, 0},
	}
	for _, tc := range cases {
		if got := Index(tc.values, tc.target); got != tc.want {
			t.Errorf("%s: Index(%v, %d) = %d, want %d", tc.name, tc.values, tc.target, got, tc.want)
		}
		if got := slices.Index(tc.values, tc.target); got != tc.want {
			t.Errorf("%s: slices.Index(%v, %d) = %d, want %d", tc.name, tc.values, tc.target, got, tc.want)
		}
	}

	type Numbers []int
	values := Numbers{4, 7, 4}
	if got := Index(values, 4); got != 0 {
		t.Errorf("Index(Numbers %v, 4) = %d, want 0", values, got)
	}
	if got := slices.Index(values, 4); got != 0 {
		t.Errorf("slices.Index(Numbers %v, 4) = %d, want 0", values, got)
	}
}

// BenchmarkIndex measures absent-target integer search on identical inputs.
// The custom search makes inputSize comparisons; timings are measurements,
// not a guaranteed winner. Compare five 200ms samples with allocations,
// recording toolchain, machine, size, and variability rather than one sample.
func BenchmarkIndex(b *testing.B) {
	const inputSize = 8
	values := make([]int, inputSize)
	for i := range values {
		values[i] = i
	}
	const target = -1

	// Setup is outside B.Loop; each measured result is checked.
	b.Run("custom", func(b *testing.B) {
		for b.Loop() {
			if got := Index(values, target); got != -1 {
				b.Fatalf("Index = %d, want -1", got)
			}
		}
	})
	b.Run("standard", func(b *testing.B) {
		for b.Loop() {
			if got := slices.Index(values, target); got != -1 {
				b.Fatalf("slices.Index = %d, want -1", got)
			}
		}
	})
}
