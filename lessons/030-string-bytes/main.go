package main

import "fmt"

func main() {
	// Index 0 is within bounds for both "A" and "é".
	s := "A"
	fmt.Println(len(s), s[0])
}
