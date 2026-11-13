package main

import (
	"fmt"
)

type Count struct{ N int }

// Value receives a copy; both Count and *Count have this method in their method sets.
func (c Count) Value() int { return c.N }

func main() {
	// An interface holds a dynamic type and value (spec: Interface types).
	// Assignment copies Count and its integer field, not a live view of original.
	// With only the initializer changed to &original, the dynamic type is *Count:
	// the copied pointer still targets original, so Value reads 9 instead of 2.
	// References retain sharing when copied (spec: Representation of values;
	// Assignment statements); copying is not a recursive clone.
	original := Count{N: 2}
	var i interface{ Value() int } = original
	original.N = 9
	fmt.Println(i.Value())
}
