package main

import (
	"fmt"
)

func double(n int) int { return n + n }

func main() {
	// Spec: Function types, Calls, The zero value. double is a function value
	// of type func(int) int; assigning it to f does not call it or capture variables.
	// A non-nil function value can be called; the zero value is nil and calling it panics.
	// f(2) returns 4; changing only the argument to 5 returns 10, printed with a newline.
	f := double
	fmt.Println(f(2))
}
