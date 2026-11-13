package main

import "fmt"

func main() {
	// k is untyped; assignment requires representability in the destination type.
	// int8 ranges from -128 to 127 (Spec: Numeric types, Representability, Assignability).
	// Changing 127 to 128 fails at compile time, not by runtime overflow.
	const k = 127
	var n int8 = k
	fmt.Println(n)
}
