package main

import "fmt"

func main() {
	n := 2
	p := &n
	q := p
	*q = 9
	fmt.Println(n, *p)
}
