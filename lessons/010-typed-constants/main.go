package main

import "fmt"

func main() {
	// Spec: Constant declarations; Assignability.
	// Untyped k is assignable to int64 because 2 is representable in int64.
	// With const k int8 = 2, k retains type int8 and is not assignable to int64.
	const k = 2
	var n int64 = k
	fmt.Println(n)
}
