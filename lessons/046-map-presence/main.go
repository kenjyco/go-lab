package main

import "fmt"

func main() {
	m := map[string]int{"x": 0}
	value, ok := m["x"]
	fmt.Println(value, ok)
}
