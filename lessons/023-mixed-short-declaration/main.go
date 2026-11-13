package main

import "fmt"

func pair(n int) (int, int) {
	return n, n + 1
}

func main() {
	var a = 1
	// Spec: Short variable declarations permit same-block reuse with the same type.
	// a is reassigned, not shadowed; b is the required new non-blank variable.
	// Adding var b int here leaves no new variable, so := fails to compile.
	a, b := pair(2)
	fmt.Println(a, b)
}
