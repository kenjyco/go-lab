package main

import "fmt"

func main() {
	const k int8 = 2
	// Spec: Conversions; Constant expressions. int64(k) is a conversion, not a function call.
	// It preserves 2 as an int64 constant; k alone retains int8 and cannot initialize n.
	var n int64 = int64(k)
	fmt.Println(n)
}
