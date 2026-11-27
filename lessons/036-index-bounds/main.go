package main

import "fmt"

// An array index must be at least zero and less than the array's length.
func main() {
	a := [2]int{2, 3}
	i := 1
	fmt.Println(a[i])
}
