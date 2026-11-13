package main

import "fmt"

func main() {
	// Spec: Array types; Composite literals. The length 2 is part of [2]int's type.
	a := [2]int{2, 3}
	// Spec: Assignment statements. An array contains its elements; assignment copies them.
	b := a
	// Writing b's element leaves a's copied-from element unchanged.
	b[0] = 9
	fmt.Println(a[0], b[0])
}
