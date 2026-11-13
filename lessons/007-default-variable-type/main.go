package main

import "fmt"

func main() {
	// Spec: Constants and Variable declarations give untyped 2 the default type int.
	// Inference makes n typed; changing only 2 to 2.5 selects float64 instead.
	var n = 2
	// fmt's %T reports the type; it is observation scaffolding here.
	fmt.Printf("%T\n", n)
}
