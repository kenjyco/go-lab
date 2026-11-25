package main

import (
	"fmt"
)

type T struct{}

// *T's method set satisfies interface{ M() }; no method call is needed.
func (p *T) M() {}

func main() {
	var p *T
	var i interface{ M() } = p
	fmt.Println(p == nil, i == nil)
}
