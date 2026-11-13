package main

import (
	"fmt"
)

type Count struct{ N int }

// Inc belongs to Count's method set; (c Count) declares its value receiver.
// Calls copy the receiver value into c, just as for a parameter (Spec: Method
// declarations; Calls; Method sets). References in a copied receiver could
// still reach shared storage: a value receiver does not imply immutability.
func (c Count) Inc() Count {
	// N is an integer field: increment only this copy, then return it.
	c.N++
	return c
}

func main() {
	// The returned Count is separate from original: print 2 3 (or 5 6 if N starts at 5).
	original := Count{N: 2}
	result := original.Inc()
	fmt.Println(original.N, result.N)
}
