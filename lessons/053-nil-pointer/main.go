package main

import "fmt"

// A pointer's zero value is nil; nil does not designate a variable.
func main() {
	n := 2
	p := &n
	q := p
	*q = 9
	fmt.Println(n)
}
