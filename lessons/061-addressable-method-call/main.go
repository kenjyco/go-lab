package main

import (
	"fmt"
)

type Count struct{ N int }

// Spec: Method sets. Inc belongs to *Count's method set, not Count's;
// only *Count satisfies the preceding goal's interface{ Inc() }.
func (c *Count) Inc() { c.N++ }

func main() {
	c := Count{N: 2}
	// Spec: Calls. Since c is addressable and *Count has Inc, c.Inc()
	// is shorthand for (&c).Inc(); either call mutates c.N from 2 to 3.
	// This call convenience does not change method sets or imply a design motive.
	c.Inc()
	fmt.Println(c.N)
}
