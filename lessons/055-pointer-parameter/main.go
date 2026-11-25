package main

import "fmt"

// Calls assign a copy of the pointer value to the parameter p.
func change(p *int) {
	*p = 9
}

func main() {
	n := 2
	change(&n)
	fmt.Println(n)
}
