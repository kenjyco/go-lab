package main

import "fmt"

func main() {
	// Spec: Map types and Composite literals permit comparable string keys.
	m := map[string]int{"x": 0}
	// Spec: Index expressions return the element zero value for a missing key.
	// The second result distinguishes a stored zero from an absent entry.
	value, ok := m["x"]
	fmt.Println(value, ok)
}
