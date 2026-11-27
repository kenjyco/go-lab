package main

import (
	"fmt"
)

func main() {
	n := 2
	f := func() int { return n }
	// Assignment updates the same n; f() reads it at call time, not creation.
	n = 5
	fmt.Println(f())
}
