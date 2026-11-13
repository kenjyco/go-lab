package main

import "fmt"

func main() {
	// Spec: Map types, Representation of values, Assignment statements.
	// Assignment copies a reference to map data, so both variables see entry updates.
	// A fresh map initializer makes independent data; neither guarantees deep copying or synchronization.
	a := map[string]int{"x": 2}
	b := a
	b["x"] = 9
	fmt.Println(a["x"], b["x"])
}
