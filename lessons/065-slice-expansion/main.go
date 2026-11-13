package main

import (
	"fmt"
)

// Spec: Passing arguments to ... parameters. Inside total, ns is []int.
func total(ns ...int) int {
	sum := 0
	for _, n := range ns {
		sum += n
	}
	return sum
}

func main() {
	s := []int{2, 3}
	// s... supplies the slice as the variadic argument list, not as one element.
	// Without ..., s would need to be one int; []int cannot serve as an int.
	fmt.Println(total(s...))
}
