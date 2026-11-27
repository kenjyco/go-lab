package main

import "fmt"

func main() {
	// A channel's zero value is nil; neither send nor receive can proceed.
	var ch chan int

	select {
	case value, ok := <-ch:
		fmt.Println("received", value, ok)
	default:
		fmt.Println("default")
	}
}
