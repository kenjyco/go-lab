package main

import "fmt"

func pair(n int) (int, int) {
	return n, n + 1
}

func main() {
	// Spec: Blank identifier; Assignment statements.
	// Results keep their positions: a receives 2; _ discards 3 and binds no readable variable.
	// With _, a := pair(2), a instead receives the second result, 3.
	a, _ := pair(2)
	fmt.Println(a)
}
