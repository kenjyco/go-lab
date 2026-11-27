package main

import (
	"fmt"
)

func double(n int) int { return n + n }

func main() {
	// A non-nil function value can be called; the zero value is nil and calling it panics.
	f := double
	fmt.Println(f(2))
}
