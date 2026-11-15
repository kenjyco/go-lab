package main

import "fmt"

func main() {
	// A channel's zero value is nil; neither send nor receive can proceed.
	var ch chan int

	// An open-empty channel also has no ready receive here, but a later send
	// can supply a value. A closed, drained channel is ready with zero, false.
	select {
	case value, ok := <-ch:
		fmt.Println("received", value, ok)
	default:
		// With no ready communication, default runs: no blocking or spin loop.
		fmt.Println("default")
	}
	// A nil channel thus disables its select case; it is not a closed channel.
}
