package main

import "fmt"

// Copying a map argument preserves its reference to the map data.
func change(m map[string]int) {
	m["x"] = 9
}

func main() {
	a := map[string]int{"x": 2}
	change(a)
	fmt.Println(a["x"])
}
