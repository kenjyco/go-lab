package main

import "fmt"

func main() {
	// Assignment copies a channel reference; it does not allocate another buffer.
	a := make(chan int, 1)
	b := a

	// The capacity-one buffer has room, so this send does not block.
	b <- 7
	// With no concurrent activity, both references observe the same queued value.
	fmt.Println(len(a), len(b))
	fmt.Println(<-b)
}
