package main

import "fmt"

func main() {
	n := 2
	// Address operator &: p has type *int and points to n.
	p := &n
	// Pointer assignment copies the target address, not the integer.
	q := p
	// Dereference operator * accesses n through either pointer.
	*q = 9
	fmt.Println(n, *p)
}
