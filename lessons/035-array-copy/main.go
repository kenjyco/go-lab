package main

import "fmt"

func main() {
	a := [2]int{2, 3}
	b := a
	b[0] = 9
	fmt.Println(a[0], b[0])
}
