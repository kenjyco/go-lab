package main

import "fmt"

// Spec: Blocks; Declarations and scope.
// A local variable's scope starts after its declaration and ends with its block.
// This lexical visibility rule does not describe storage lifetime.
func main() {
	{
		inner := 2
		fmt.Println(inner)
	}
}
