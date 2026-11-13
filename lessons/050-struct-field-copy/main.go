package main

import "fmt"

func main() {
	// Spec: Struct types and Composite literals; this anonymous struct holds an int.
	a := struct{ N int }{N: 2}
	// Spec: Assignment statements; copying the struct copies its field value.
	b := a
	// Spec: Selectors; changing b.N leaves a.N unchanged.
	b.N = 9
	fmt.Println(a.N, b.N)
}
