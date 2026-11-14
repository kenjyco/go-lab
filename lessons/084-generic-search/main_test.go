package main

import "testing"

func TestGenericIndex(t *testing.T) {
	// Calls infer T from concrete arguments: int here, string below.
	if got := Index([]int{4, 7, 4}, 4); got != 0 {
		t.Errorf("integer probe: got %d, want 0", got)
	}
	probeTarget, probeWant := "a", 0
	if got := Index([]string{"a", "b", "a"}, probeTarget); got != probeWant {
		t.Errorf("string probe: got %d, want %d", got, probeWant)
	}

	// Fixed cases retain the contract independently of either probe.
	intCases := []struct {
		name   string
		values []int
		target int
		want   int
	}{
		{"empty", []int{}, 4, -1},
		{"absent", []int{4, 7, 4}, 8, -1},
		{"duplicate", []int{4, 7, 4}, 4, 0},
		{"later", []int{4, 7, 4}, 7, 1},
	}
	for _, tc := range intCases {
		if got := Index(tc.values, tc.target); got != tc.want {
			t.Errorf("int/%s: Index(%v, %d) = %d, want %d", tc.name, tc.values, tc.target, got, tc.want)
		}
	}

	stringCases := []struct {
		name   string
		values []string
		target string
		want   int
	}{
		{"empty", []string{}, "a", -1},
		{"absent", []string{"a", "b", "a"}, "z", -1},
		{"duplicate", []string{"a", "b", "a"}, "a", 0},
		{"later", []string{"a", "b", "a"}, "b", 1},
	}
	for _, tc := range stringCases {
		if got := Index(tc.values, tc.target); got != tc.want {
			t.Errorf("string/%s: Index(%v, %q) = %d, want %d", tc.name, tc.values, tc.target, got, tc.want)
		}
	}
}
