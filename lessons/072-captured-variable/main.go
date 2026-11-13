package main

import (
	"fmt"
)

func main() {
	// Spec: Function literals; Declarations and scope. The closure shares
	// the enclosing n, unlike initializing a separate scalar copy (Goal 013).
	// This function body form also applies to later deferred and concurrent work.
	n := 2
	f := func() int { return n }
	// Assignment updates the same n; f() reads it at call time, not creation.
	// Changing only this assignment to n = 9 makes the call return 9 instead of 5.
	n = 5
	fmt.Println(f())
}
