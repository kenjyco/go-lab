package main

import "fmt"

// Spec: Pointer types, The zero value, and Address operators.
// A pointer's zero value is nil; nil does not designate a variable.
func main() {
	// Copying p into q makes both pointers designate n.
	n := 2
	p := &n
	q := p
	*q = 9
	fmt.Println(n)
}
