package main

import (
	"fmt"
)

// Spec: Alias declarations, Type definitions, Assignability, Conversions.
// Count is another name for int, not a distinct type.
// Removing only = defines a distinct Count with underlying type int;
// assigning c to n then fails: both types are defined, despite that shared
// underlying type. Explicit int(c) would resolve it (not another variation).
// Neither int nor Count accepts nil; this integer assignment copies a value,
// not a reference to shared storage as a copied slice field can.
type Count = int

func main() {
	// The untyped constant 2 fits Count even in the defined-type variation;
	// c is a typed variable, so that constant rule cannot make c assignable.
	var c Count = 2
	var n int = c
	fmt.Println(n)
}
