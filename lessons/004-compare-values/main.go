package main

import "fmt"

func main() {
	// Spec: Boolean types and Comparison operators define true/false comparison results.
	// 2 < 3 is true; replacing 2 with 4 makes it false.
	// Println prints the boolean and a newline; it does not choose a branch.
	fmt.Println(2 < 3)
}
