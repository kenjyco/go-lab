package main

import (
	"fmt"

	"example.com/go-lab/lessons/079-exported-operation/calc"
)

func main() {
	// The imported package exposes Double, but not its lowercase helper.
	fmt.Println(calc.Double(2))
}
