package main

import "fmt"

// Calls copy the slice descriptor; Slice types retain a reference to shared elements.
func change(s []int) {
	// Assignment to an element changes shared storage; s = []int{9} only rebinds s.
	s[0] = 9
}

func main() {
	a := []int{2}
	change(a)
	fmt.Println(a[0])
}
