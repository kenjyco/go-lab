package main

import (
	"fmt"
)

// Spec: Function types; Passing arguments to ... parameters.
// The final parameter ns ...int has type []int inside total;
// separate int arguments become its elements in order.
func total(ns ...int) int {
	sum := 0
	// Range visits each slice element; _ discards the index.
	for _, n := range ns {
		sum += n
	}
	return sum
}

func main() {
	// Elements 2 and 3 sum to 5; changing only 3 to 4 makes the sum 6.
	// Println prints the result with a newline; its results are outside this goal.
	fmt.Println(total(2, 3))
}
