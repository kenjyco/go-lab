package main

import "fmt"

// change receives the argument value in its own local parameter n.
func change(n int) {
	n = 5
	fmt.Println(n)
}

// Value passing does not imply that all storage reachable from a value is independent.
func main() {
	var n = 2
	change(n)
	fmt.Println(n)
}
