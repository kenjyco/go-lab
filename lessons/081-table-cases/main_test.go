package main

import "testing"

func TestDoubleCases(t *testing.T) {
	// An ordinary slice of anonymous structs holds cases of one property.
	cases := []struct {
		input int
		want  int
	}{
		{input: 0, want: 0},
		{input: 2, want: 4},
		{input: 5, want: 10},
	}

	// Range copies each struct's integer fields; the table stays unchanged.
	for _, tc := range cases {
		got := double(tc.input)
		if got != tc.want {
			// Errorf marks failure but continues, reporting every mismatched case.
			t.Errorf("double(%d): got %d, want %d", tc.input, got, tc.want)
		}
	}
}
