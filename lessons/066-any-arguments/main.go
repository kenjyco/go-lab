package main

import (
	"fmt"
)

// Each element of xs holds its own dynamic type and value. A []int cannot be passed as []any.
func show(xs ...any) {
	for _, x := range xs {
		fmt.Println(x)
	}
}

func main() {
	show(2, "a")
}
