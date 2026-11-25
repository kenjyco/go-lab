package main

import "fmt"

func main() {
	backing := [2]int{2, 3}
	a := backing[:]
	b := a
	b[0] = 9
	fmt.Println(a[0], b[0])
}
