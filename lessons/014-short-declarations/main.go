package main

import "fmt"

func main() {
	// Spec: Short variable declarations — := declares a local variable.
	n := 2
	// Spec: Assignment statements — = assigns to the existing n.
	// Using := here instead fails: no variable is new in this scope.
	n = 5
	fmt.Println(n)
}
