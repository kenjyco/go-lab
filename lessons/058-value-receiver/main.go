package main

import (
	"fmt"
)

type Count struct{ N int }

// Inc belongs to Count's method set and receives a copy of the Count value.
// References in a copied receiver can still reach shared storage, so a value
// receiver does not guarantee immutability.
func (c Count) Inc() Count {
	c.N++
	return c
}

func main() {
	original := Count{N: 2}
	result := original.Inc()
	fmt.Println(original.N, result.N)
}
