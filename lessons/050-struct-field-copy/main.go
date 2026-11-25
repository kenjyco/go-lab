package main

import "fmt"

func main() {
	a := struct{ N int }{N: 2}
	b := a
	b.N = 9
	fmt.Println(a.N, b.N)
}
