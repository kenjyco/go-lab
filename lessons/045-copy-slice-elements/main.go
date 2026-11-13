package main

import "fmt"

func main() {
	a := []int{2, 3}
	// make provides separate element storage; copy fills the existing destination.
	// Spec: Appending to and copying slices; Representation of values.
	// copy transfers elements, not a recursive clone of storage they reference.
	b := make([]int, len(a))
	copy(b, a)
	b[0] = 9
	fmt.Println(a[0], b[0])
}
