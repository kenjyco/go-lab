package main

import "fmt"

func main() {
	// Reading byte zero requires a nonempty string.
	s := "A"
	fmt.Println(len(s), s[0])
}
