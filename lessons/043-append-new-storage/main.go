package main

import "fmt"

func main() {
	// Exceeding capacity requires new backing storage; no exact growth factor is guaranteed.
	a := make([]int, 1, 1)
	a[0] = 2
	b := append(a, 7)
	b[0] = 9
	fmt.Println(a[0], b[0])
}
