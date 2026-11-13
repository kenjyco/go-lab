package main

import "fmt"

func main() {
	// Struct assignment copies fields, including the slice descriptor (Spec: Struct types; Assignment statements).
	// The copied descriptor still refers to the same backing array (Spec: Representation of values).
	a := struct{ Values []int }{Values: []int{2}}
	b := a
	b.Values[0] = 9
	fmt.Println(a.Values[0], b.Values[0])
}
