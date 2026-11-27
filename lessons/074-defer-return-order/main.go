package main

import (
	"fmt"
)

func main() {
	// Defers belong to the enclosing function, even when registered inside a loop.
	defer fmt.Println(1)
	defer fmt.Println(2)

	early := false
	if early {
		return
	}
	fmt.Println(3)
}
