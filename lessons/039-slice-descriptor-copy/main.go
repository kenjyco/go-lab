package main

import "fmt"

func main() {
	backing := [3]int{2, 3, 4}
	a := backing[:]
	b := a
	b = b[:2]
	fmt.Println(len(a), len(b))
}
