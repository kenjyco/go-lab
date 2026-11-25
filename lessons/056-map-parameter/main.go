package main

import "fmt"

// Calls pass the map value, including its reference to map data, by value.
// Map types and Representation of values explain why this update is shared.
func change(m map[string]int) {
	m["x"] = 9
}

// The caller reads the entry after change returns.
func main() {
	a := map[string]int{"x": 2}
	change(a)
	fmt.Println(a["x"])
}
