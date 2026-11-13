package main

import "fmt"

func main() {
	a, b := 2, 3
	// Go spec, Assignment statements: evaluate right-hand values before storing.
	// Separate a = b; b = a statements would reuse the replaced a, yielding 3 3.
	a, b = b, a
	fmt.Println(a, b)
}
