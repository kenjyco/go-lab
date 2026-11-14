package main

import "testing"

func TestFirstMatch(t *testing.T) {
	probeTarget, probeWant := 4, 0
	probe := []int{4, 7, 4}
	if got := Index(probe, probeTarget); got != probeWant {
		t.Errorf("Index(%v, %d) = %d, want %d", probe, probeTarget, got, probeWant)
	}

	// These fixed boundaries remain independent of the focused probe.
	cases := []struct {
		name   string
		values []int
		target int
		want   int
	}{
		{name: "empty", values: []int{}, target: 4, want: -1},
		{name: "absent", values: []int{4, 7, 4}, target: 8, want: -1},
		{name: "duplicate", values: []int{7, 4, 4}, target: 4, want: 1},
	}
	for _, tc := range cases {
		if got := Index(tc.values, tc.target); got != tc.want {
			t.Errorf("%s: Index(%v, %d) = %d, want %d", tc.name, tc.values, tc.target, got, tc.want)
		}
	}
}
