package main

import "testing"

func TestConstraint(t *testing.T) {
	integers := []struct {
		name   string
		values []int
		target int
		want   int
	}{
		{"duplicate first match", []int{4, 7, 4}, 4, 0},
		{"later match", []int{4, 7, 4}, 7, 1},
		{"absent", []int{4, 7, 4}, 9, -1},
		{"empty", []int{}, 4, -1},
		{"nil", nil, 4, -1},
	}
	for _, tc := range integers {
		if got := Index(tc.values, tc.target); got != tc.want {
			t.Errorf("integer %s: Index(%v, %d) = %d, want %d", tc.name, tc.values, tc.target, got, tc.want)
		}
	}

	strings := []struct {
		name   string
		values []string
		target string
		want   int
	}{
		{"duplicate first match", []string{"a", "b", "a"}, "a", 0},
		{"later match", []string{"a", "b", "a"}, "b", 1},
		{"absent", []string{"a", "b", "a"}, "z", -1},
		{"empty", []string{}, "a", -1},
		{"nil", nil, "a", -1},
	}
	for _, tc := range strings {
		if got := Index(tc.values, tc.target); got != tc.want {
			t.Errorf("string %s: Index(%v, %q) = %d, want %d", tc.name, tc.values, tc.target, got, tc.want)
		}
	}
}
