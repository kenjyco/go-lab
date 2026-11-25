package main

import "fmt"

func main() {
	// Constant arithmetic promises neither unlimited runtime integers nor compiler resources.
	const k = 100000000000000000000
	fmt.Println(k - k + 1)
}
