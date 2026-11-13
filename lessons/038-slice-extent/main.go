package main

import "fmt"

func main() {
	a := [3]int{2, 3, 4}
	// Slicing views the backing array without copying its elements.
	// Per the spec's Slice expressions and Length and capacity rules,
	// length bounds indexing; capacity limits extension from the slice's start.
	s := a[:2]
	fmt.Println(len(s), cap(s))
}
