package main

import (
	"fmt"
)

func main() {
	n := 2
	// The argument is evaluated when the deferred call is registered.
	defer fmt.Println(n)

	n = 5
	fmt.Println(n)
}
