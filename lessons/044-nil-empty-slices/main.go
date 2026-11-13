package main

import "fmt"

func main() {
	// Spec: The zero value and Slice types distinguish nil from initialized empty slices.
	// Both lengths are zero; make produces a non-nil empty slice.
	var a []int
	b := make([]int, 0)
	// Spec: Comparison operators allow comparing slices to nil, not to each other.
	fmt.Println(len(a), len(b), a == nil, b == nil)
}
