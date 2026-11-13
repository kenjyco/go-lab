package main

import "fmt"

func main() {
	// Spec: Making slices, maps and channels; Slice types; The zero value.
	// make sets length and capacity separately and zeroes the backing elements.
	// The int zero value is 0; only the length determines valid element indices.
	s := make([]int, 1, 2)
	fmt.Println(len(s), cap(s), s[0])
}
