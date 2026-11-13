package main

import "fmt"

// Spec: Integer literals, Floating-point literals, Arithmetic operators, Constants.
// Integer division truncates toward zero: 5 / 2 is the integer constant 2.
// With 5.0, the constant expression is floating-point and yields 2.5.
// The operands, not just /, determine division; numeric types do not all mix automatically.
func main() {
	fmt.Println(5 / 2)
}
