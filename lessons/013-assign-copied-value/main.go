package main

import "fmt"

func main() {
	var a = 2
	// Variable declarations initialize b with a's current value, not a connection to a.
	var b = a
	// Assignment replaces only a's stored value; b keeps its copied integer.
	a = 5
	// Changing a's initializer would affect b; reassigning a here does not.
	fmt.Println(a, b)
}
