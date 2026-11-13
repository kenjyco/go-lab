package main

import (
	"fmt"
)

// any aliases interface{} (Spec: Interface types; src/builtin/builtin.go).
// Per the spec's variadic argument rules, xs is []any inside show;
// each element holds its own dynamic type and value. []int is not assignable to []any.
func show(xs ...any) {
	for _, x := range xs {
		// Println's a ...any input likewise accepts multiple mixed operands.
		// Here each call prints one value; result interpretation comes later.
		fmt.Println(x)
	}
}

func main() {
	// The elements hold int(2) and string("a"); replacing "a" with true
	// changes only the second element to bool(true), hence the second output line.
	show(2, "a")
}
