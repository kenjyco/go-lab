package main

import (
	"fmt"
	"strconv"
)

func main() {
	// Atoi parses a decimal integer in the range of int.
	n, err := strconv.Atoi("2")
	if err != nil {
		// Use a stable label so the caller does not depend on the library error text.
		fmt.Println("parse failed")
		return
	}
	fmt.Println(n)
}
