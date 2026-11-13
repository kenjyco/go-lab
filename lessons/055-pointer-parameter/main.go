package main

import "fmt"

// Calls assign a copy of the pointer value to the parameter p.
func change(p *int) {
	// Assignment through *p changes the caller's pointed-to variable.
	// Rebinding p to &other instead changes only the local parameter.
	*p = 9
}

func main() {
	n := 2
	change(&n)
	fmt.Println(n)
}
