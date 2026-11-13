package main

import "fmt"

func main() {
	// Spec: Map types, Index expressions, and Run-time panics.
	// An empty map literal initializes storage; insertion succeeds.
	// A nil map reads as zero, but insertion compiles then panics at runtime.
	m := map[string]int{}
	m["x"] = 2
	fmt.Println(m["x"])
}
