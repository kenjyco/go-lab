package main

import (
	"fmt"
)

// Inside total, the variadic parameter has type []int.
func total(ns ...int) int {
	sum := 0
	for _, n := range ns {
		sum += n
	}
	return sum
}

func main() {
	fmt.Println(total(2, 3))
}
