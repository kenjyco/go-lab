package main

import "fmt"

func main() {
	// Spec: For statements — initializer runs once, condition precedes each
	// iteration, and the post assignment runs after each completed body.
	// Spec: Blocks — i is scoped to this for statement, including its body.
	// Moving init before and post into this body preserves its trace;
	// that rewrite is not generally equivalent for bodies with continue.
	for i := 0; i < 3; i = i + 1 {
		fmt.Println(i)
	}
}
