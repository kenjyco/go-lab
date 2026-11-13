package main

import "fmt"

// Spec: Function declarations and Function types: double names a function
// with parameter n of type int and a single int result.
func double(n int) int {
	// Spec: Return statements: n + n supplies the result to the caller.
	return n + n
}

func main() {
	// Spec: Calls: argument 2 initializes n; double returns 4 for Println.
	fmt.Println(double(2))
}
