package main

import "fmt"

// pair returns the input first and a value computed from it second.
func pair(n int) (int, int) {
	return n, n + 1
}

func main() {
	a, b := pair(2)
	fmt.Println(a, b)
}
