package main

import "fmt"

func main() {
	// Spec: The zero value and Map types define an uninitialized map as nil.
	// Index expressions: a missing key yields the element zero value and false.
	// Reading a nil map is defined; inserting into it would panic.
	var m map[string]int
	value, ok := m["x"]
	fmt.Println(value, ok)
}
