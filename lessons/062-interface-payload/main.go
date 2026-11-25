package main

import (
	"fmt"
)

type Count struct{ N int }

// Value receives a copy; both Count and *Count have this method in their method sets.
func (c Count) Value() int { return c.N }

func main() {
	original := Count{N: 2}
	var i interface{ Value() int } = original
	original.N = 9
	fmt.Println(i.Value())
}
