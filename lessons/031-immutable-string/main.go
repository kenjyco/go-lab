package main

import "fmt"

func main() {
	// Spec: String types, Index expressions, Assignment statements.
	// Strings are immutable byte sequences; indexing reads a byte.
	// Reassigning s replaces its value; assigning s[0] is not allowed.
	s := "A"
	fmt.Println(s[0])
}
