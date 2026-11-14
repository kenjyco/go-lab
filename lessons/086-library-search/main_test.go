package main

import (
	"slices"
	"testing"
)

func TestIndexAgreement(t *testing.T) {
	// slices.Index specifies the first match, or -1 when absent.
	// Fixed expectations check that contract as well as agreement.
	cases := []struct {
		name   string
		s      Numbers
		target int
		want   int
	}{
		{name: "nil", s: nil, target: 4, want: -1},
		{name: "empty", s: Numbers{}, target: 4, want: -1},
		{name: "absent", s: Numbers{4, 7, 4}, target: 8, want: -1},
		{name: "ordinary", s: Numbers{4, 7, 9}, target: 7, want: 1},
		{name: "duplicate", s: Numbers{4, 7, 4}, target: 4, want: 0},
	}
	for _, tc := range cases {
		custom := Index(tc.s, tc.target)
		library := slices.Index(tc.s, tc.target)
		if custom != tc.want || library != tc.want {
			t.Errorf("%s: input %v, target %d: custom %d, library %d; want %d", tc.name, tc.s, tc.target, custom, library, tc.want)
		}
	}
	// These cases observe agreement, not a proof for every input.
	// The custom search adds no capability here; prefer slices.Index to avoid
	// maintaining a second implementation of the same library contract.
}
