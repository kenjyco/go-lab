package main

import "fmt"

// double takes an int parameter named n and returns one int.
func double(n int) int {
	return n + n
}

func main() {
	fmt.Println(double(2))
}
