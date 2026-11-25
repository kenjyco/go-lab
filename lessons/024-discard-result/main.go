package main

import "fmt"

func pair(n int) (int, int) {
	return n, n + 1
}

func main() {
	a, _ := pair(2)
	fmt.Println(a)
}
