package main

import "fmt"

// Printf accepts ...any, so type checking alone permits a string argument.
// Vet's printf analyzer checks that %d receives an appropriate integer value;
// its diagnostic is neither a runtime failure nor proof of all properties.
func main() {
	fmt.Printf("%d\n", 2)
}
