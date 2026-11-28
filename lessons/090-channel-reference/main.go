package main

import "fmt"

func main() {
	// Copying a channel value preserves its identity. Each make(chan int, 1) creates a new channel.
	a := make(chan int, 1)
	b := a

	// The capacity-one buffer has room, so this send does not block.
	b <- 7
	// With no concurrent sends or receives, each len reports a stable queue length.
	fmt.Println(len(a), len(b))
	fmt.Println(<-b)
}
