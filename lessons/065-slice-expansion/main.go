package main

import (
	"fmt"
)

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
	fmt.Println(total(s...))
}
