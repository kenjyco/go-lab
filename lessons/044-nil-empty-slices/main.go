package main

import "fmt"

func main() {
	var a []int
	b := make([]int, 0)
	fmt.Println(len(a), len(b), a == nil, b == nil)
}
