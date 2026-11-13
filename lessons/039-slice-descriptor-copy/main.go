package main

import "fmt"

func main() {
	backing := [3]int{2, 3, 4}
	a := backing[:]
	// Assignment copies length, capacity, and a reference to backing storage.
	b := a
	// Reslicing changes only b's descriptor; a keeps its length.
	b = b[:2]
	fmt.Println(len(a), len(b))
}
