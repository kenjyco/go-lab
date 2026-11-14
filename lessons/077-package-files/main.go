package main

import "fmt"

func main() {
	// Explicit filenames select the compilation unit; neighbors are not added.
	// Selecting only main.go leaves double undefined, even beside helper.go.
	fmt.Println(double(2))
}
