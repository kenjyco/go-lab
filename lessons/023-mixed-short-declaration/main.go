package main

import "fmt"

func pair(n int) (int, int) {
	return n, n + 1
}

func main() {
	var a = 1
	a, b := pair(2)
	fmt.Println(a, b)
}
