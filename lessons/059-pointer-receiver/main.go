package main

import (
	"fmt"
)

type Count struct{ N int }

// Spec: Method declarations, Selectors, Calls. The receiver gets a pointer
// value; c.N selects (*c).N, so Inc modifies the pointed-to Count, not a copy.
func (c *Count) Inc() { c.N++ }

func main() {
	c := Count{N: 2}
	// Pass &c explicitly; implicit address-taking is outside this example.
	(&c).Inc()
	// The target now has N == 3 (or 6 when initialized to 5).
	fmt.Println(c.N)
}
