package main

import "fmt"

func main() {
	// Spec: IncDec statements makes i++ a statement, not a value-producing expression.
	// Spec: For statements runs the post statement after each completed iteration.
	// Replacing i++ with i = i + 1 preserves the trace: 0, 1, 2.
	for i := 0; i < 3; i++ {
		fmt.Println(i)
	}
}
