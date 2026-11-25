package main

import "fmt"

func main() {
	a := [3]int{2, 3, 4}
	s := a[:2]
	fmt.Println(len(s), cap(s))
}
