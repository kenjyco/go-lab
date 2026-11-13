package main

import "fmt"

// Spec: Index expressions; Run-time panics.
// An array's valid indices run from zero through len(a)-1: here, 0 and 1.
// A variable index is checked at runtime; a constant out-of-range index is a compile error.
func main() {
	a := [2]int{2, 3}
	i := 1
	fmt.Println(a[i])
}
