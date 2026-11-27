package main

import (
	"fmt"
)

func main() {
	// fmt.Println returns (bytes written, write error) for output to stdout.
	n, err := fmt.Println("a")
	if err != nil {
		fmt.Println("print failed")
		return
	}
	// This report is observational: its own byte count and error are discarded.
	fmt.Println(n, err == nil)
}
