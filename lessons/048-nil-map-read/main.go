package main

import "fmt"

func main() {
	var m map[string]int
	value, ok := m["x"]
	fmt.Println(value, ok)
}
