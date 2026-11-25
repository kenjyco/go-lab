package main

import "fmt"

func main() {
	a := map[string]int{"x": 2}
	b := a
	b["x"] = 9
	fmt.Println(a["x"], b["x"])
}
