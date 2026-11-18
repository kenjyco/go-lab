package main

import (
	"fmt"

	"example.com/go-lab/extensions/advanced-core/10-core-initialization/seed"
)

var M = mark("main.var", seed.A)

func mark(label string, value int) int {
	fmt.Println(label)
	return value
}

func init() {
	fmt.Println("main.init")
}

func main() {
	fmt.Println("main")
}
