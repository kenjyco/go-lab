package seed

import "fmt"

var A = mark("seed.A", B)
var B = mark("seed.B", 2)

func mark(label string, value int) int {
	fmt.Println(label)
	return value
}

func init() {
	fmt.Println("seed.init")
}
