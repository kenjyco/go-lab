package main

import "fmt"

// Spec: Function types and Return statements give pair two int results in order.
func pair(n int) (int, int) {
	return n, n + 1
}

func main() {
	// Spec: Assignment statements initialize a from the first result, b from the second.
	a, b := pair(2)
	fmt.Println(a, b)
}
