package main

import (
	"fmt"
)

// In a type declaration, an equals sign introduces an alias.
type Count = int

func main() {
	var c Count = 2
	var n int = c
	fmt.Println(n)
}
