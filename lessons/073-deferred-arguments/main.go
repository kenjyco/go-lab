package main

import (
	"fmt"
)

func main() {
	n := 2
	// Spec: Defer statements; Calls. The argument n is evaluated now (2);
	// invocation waits until main returns, rather than reading n again then.
	// A closure reading n later would be a distinct experiment.
	defer fmt.Println(n)

	// This assignment does not change the saved argument: print 5 now, 2 on return.
	n = 5
	fmt.Println(n)
}
