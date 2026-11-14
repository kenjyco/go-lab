package main

import "testing"

func TestDefinedSlice(t *testing.T) {
	cases := []struct {
		name   string
		values Numbers
		target int
		want   int
	}{
		{name: "nil", values: nil, target: 4, want: -1},
		{name: "empty", values: Numbers{}, target: 4, want: -1},
		{name: "absent", values: Numbers{4, 7, 4}, target: 9, want: -1},
		{name: "ordinary", values: Numbers{4, 7, 4}, target: 7, want: 1},
		{name: "duplicate", values: Numbers{4, 7, 4}, target: 4, want: 0},
	}
	for _, tc := range cases {
		if got := Index(tc.values, tc.target); got != tc.want {
			t.Errorf("%s: Index(%v, %d) = %d, want %d", tc.name, tc.values, tc.target, got, tc.want)
		}
	}
}
