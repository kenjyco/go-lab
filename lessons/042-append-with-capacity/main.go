package main

import "fmt"

func main() {
	a := make([]int, 1, 2)
	b := append(a, 7)
	fmt.Println(len(a), len(b), a[:2][1])
}
