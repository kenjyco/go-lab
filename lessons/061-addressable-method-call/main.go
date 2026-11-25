package main

import (
	"fmt"
)

type Count struct{ N int }

// Inc is in the method set of *Count. Only *Count implements interface{ Inc() } here.
func (c *Count) Inc() { c.N++ }

func main() {
	c := Count{N: 2}
	c.Inc()
	fmt.Println(c.N)
}
