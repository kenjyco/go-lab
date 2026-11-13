package main

import "fmt"

func main() {
	// Spec: Slice types; Appending to and copying slices.
	// Exceeding capacity requires new backing storage; no exact growth factor is guaranteed.
	a := make([]int, 1, 1)
	a[0] = 2
	b := append(a, 7)
	b[0] = 9
	// With initial capacity 2, append reuses storage and both elements become 9.
	fmt.Println(a[0], b[0])
}
