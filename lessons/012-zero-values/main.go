package main

import "fmt"

func main() {
	// Spec: The zero value; Variable declarations. No initializer means the type's zero value.
	var n int
	var b bool
	var s string
	// int is 0, bool is false, and string is ""; reference-bearing types come later.
	// In a disposable copy, initializing only n to 7 gives 7 false true.
	fmt.Println(n, b, s == "")
}
