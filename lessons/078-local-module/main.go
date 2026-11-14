package main

import (
	"fmt"

	"example.com/go-lab/lessons/078-local-module/calc"
)

// The module path plus the package directory determines the import path.
// The imported package clause supplies the qualifier calc.
// A package-oriented command selects source files by directory.
func main() {
	fmt.Println(calc.Double(2))
}
