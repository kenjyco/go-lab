package main

import (
	"fmt"
)

func main() {
	// fmt.Println returns (bytes written, write error) for output to stdout.
	// The count includes the newline: "a" needs 2 bytes; UTF-8 "é" needs 3.
	n, err := fmt.Println("a")
	if err != nil {
		fmt.Println("print failed")
		return
	}
	// On functioning stdout, the first call succeeds with a nil error.
	// Spec: Expression statements and Calls permit discarding call results,
	// as earlier lessons did; error handling is now explicit for the first call.
	// This report is observational: its own byte count and error are discarded.
	fmt.Println(n, err == nil)
}
