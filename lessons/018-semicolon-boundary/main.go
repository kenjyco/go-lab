package main

import "fmt"

// Spec: Semicolons — a line's final ) token triggers semicolon insertion.
// Spec: Function declarations — moving only { below main() inserts a semicolon
// before the function body, so the declaration no longer parses.
func main() {
	fmt.Println(5)
}
