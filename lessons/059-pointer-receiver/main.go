package main

import (
	"fmt"
)

type Count struct{ N int }

// Inc receives a copy of the pointer and increments N in the Count it points to.
// The selector c.N means (*c).N.
func (c *Count) Inc() { c.N++ }

func main() {
	c := Count{N: 2}
	// Pass &c explicitly; implicit address-taking is outside this example.
	(&c).Inc()
	fmt.Println(c.N)
}
