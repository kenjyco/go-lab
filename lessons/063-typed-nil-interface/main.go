package main

import (
	"fmt"
)

type T struct{}

// *T's method set satisfies interface{ M() }; no method call is needed.
func (p *T) M() {}

func main() {
	// Spec: The zero value; Interface types; Comparison operators.
	// p's zero value is nil; i holds dynamic type *T and a nil pointer value.
	// Only an interface with neither dynamic type nor dynamic value equals nil.
	// Replacing the initializer p with literal nil makes both comparisons true.
	// This distinction also matters for error results containing typed nil pointers.
	var p *T
	var i interface{ M() } = p
	fmt.Println(p == nil, i == nil)
}
