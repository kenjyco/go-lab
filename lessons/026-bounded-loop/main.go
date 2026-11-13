package main

import "fmt"

func main() {
	// The short declaration initializes i once, before the loop.
	i := 0
	// Spec: For statements recheck the condition before each iteration.
	// Assignment statements update i; at 3 the condition is false.
	// Changing < to <= admits one more iteration, printing 3 as well.
	for i < 3 {
		fmt.Println(i)
		i = i + 1
	}
}
