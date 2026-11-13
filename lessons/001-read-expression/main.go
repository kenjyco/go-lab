package main

import "fmt"

// After initialization, execution enters main.
// The shell prefix GOTOOLCHAIN=local selects the installed toolchain; it is not Go syntax.
func main() {
	// The addition expression is evaluated before printing; Println adds a newline.
	fmt.Println(2 + 3)
}
