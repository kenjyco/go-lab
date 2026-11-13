package main

import (
	"fmt"
)

type Count struct{ N int }

// Inc receives a pointer and mutates the Count it points to.
func (c *Count) Inc() { c.N++ }

func main() {
	c := Count{N: 2}
	// Spec: Interface types; Method sets; Implementing an interface.
	// *Count's method set includes Inc; Count's does not. Thus &c satisfies
	// interface{ Inc() }, but changing &c to c fails to compile: interface
	// satisfaction does not use method-call convenience to take c's address.
	var i interface{ Inc() } = &c
	i.Inc()
	// The interface calls Inc on &c, so c.N changes from 2 to 3.
	fmt.Println(c.N)
}
