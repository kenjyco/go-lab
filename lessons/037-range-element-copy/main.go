package main

import "fmt"

func main() {
	a := [2]int{2, 3}
	for i, v := range a {
		_ = i
		v = 9
		fmt.Println(v)
	}
	fmt.Println(a[0], a[1])
}
