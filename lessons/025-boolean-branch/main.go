package main

import "fmt"

func main() {
	var n = 0
	// Spec: If statements require a boolean condition; each branch is a lexical block.
	// Spec: Comparison operators: 0 > 0 is false; 0 >= 0 is true.
	// The labels identify paths; the comparison determines which includes zero.
	if n > 0 {
		fmt.Println("nonnegative")
	} else {
		fmt.Println("nonpositive")
	}
}
