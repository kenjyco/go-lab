package main

import "fmt"

// Spec (Calls): a call allocates parameter storage and assigns argument values to it.
// Spec (Assignment statements): n = 5 replaces the parameter's value, not the caller's.
func change(n int) {
	n = 5
	fmt.Println(n)
}

// Value passing does not imply that all storage reachable from a value is independent.
func main() {
	var n = 2
	change(n)
	fmt.Println(n)
}
