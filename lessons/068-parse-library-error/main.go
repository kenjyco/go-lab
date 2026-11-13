package main

import (
	"fmt"
	"strconv"
)

func main() {
	// Contract: strconv.Atoi parses a decimal string into an int (like ParseInt(s, 10, 0)).
	// Reference: strconv.Atoi documentation; $GOROOT/src/strconv/number.go.
	// Its (int, error) results use ordinary assignment and branching, not exceptions.
	n, err := strconv.Atoi("2")
	if err != nil {
		// Input "two" yields the documented strconv.ErrSyntax category;
		// use a stable label rather than depending on human-readable error text.
		fmt.Println("parse failed")
		return
	}
	// A nil error signals success: "2" produces 2; an early return skips this on failure.
	fmt.Println(n)
}
