package main

import "fmt"

func main() {
	// Spec: String types, Length and capacity, and Index expressions.
	// Strings are byte sequences: len counts bytes; indexing yields a byte.
	// UTF-8 "é" has two bytes, starting with 195, not a whole character.
	// Index 0 is within bounds for both "A" and "é".
	s := "A"
	fmt.Println(len(s), s[0])
}
