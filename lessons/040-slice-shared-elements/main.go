package main

import "fmt"

func main() {
	backing := [2]int{2, 3}
	a := backing[:]
	// Assignment copies the slice descriptor, not the backing array.
	// Spec: Representation of values; Slice types; Assignment statements.
	b := a
	// The shared element changes; both slices retain length and capacity 2.
	b[0] = 9
	fmt.Println(a[0], b[0])
}
