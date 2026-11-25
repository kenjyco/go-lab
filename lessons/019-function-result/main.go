package main

import "fmt"

// Spec: Function declarations and Function types: double names a function
// with parameter n of type int and a single int result.
func double(n int) int {
	return n + n
}

func main() {
	fmt.Println(double(2))
}
