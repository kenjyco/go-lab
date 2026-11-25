package main

import (
	"fmt"
)

type Count struct{ N int }

// Inc receives a pointer and mutates the Count it points to.
func (c *Count) Inc() { c.N++ }

func main() {
	c := Count{N: 2}
	var i interface{ Inc() } = &c
	i.Inc()
	fmt.Println(c.N)
}
