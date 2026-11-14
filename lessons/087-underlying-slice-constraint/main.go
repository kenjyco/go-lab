package main

import "slices"

// Numbers is a distinct defined type, not an alias for []int.
type Numbers []int

// Index is a signature probe; prefer slices.Index for ordinary searches.
// S admits slice types whose underlying type is []E, including Numbers.
// E separately permits element equality; interface elements with incomparable
// dynamic values can still panic during comparison.
// Without the tilde, S admits []E itself but not the distinct Numbers type.
func Index[S ~[]E, E comparable](s S, target E) int {
	return slices.Index(s, target)
}

func main() {}
