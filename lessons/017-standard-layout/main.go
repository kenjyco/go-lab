package main

import "fmt"

// gofmt without -w prints canonical source, leaving this file unchanged.
// Spec: Source code representation; Semicolons. Keep tokens on their lines.
// Spacing does not change 2+3: fmt.Println prints 5 followed by a newline.
func main() {
fmt.Println(  2+3  )
}
