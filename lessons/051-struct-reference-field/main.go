package main

import "fmt"

func main() {
	a := struct{ Values []int }{Values: []int{2}}
	b := a
	b.Values[0] = 9
	fmt.Println(a.Values[0], b.Values[0])
}
