package main

import "fmt"

func main() {
	// Declare n and initialize it with the chosen value; this is not textual substitution.
	var n = 2
	// Both occurrences of n read the same variable value.
	fmt.Println(n + n)
}
