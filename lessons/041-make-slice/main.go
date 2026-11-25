package main

import "fmt"

func main() {
	s := make([]int, 1, 2)
	fmt.Println(len(s), cap(s), s[0])
}
