package main

import "fmt"

func main() {
	a := []int{2, 3}
	// copy transfers elements, not a recursive clone of storage they reference.
	b := make([]int, len(a))
	copy(b, a)
	b[0] = 9
	fmt.Println(a[0], b[0])
}
