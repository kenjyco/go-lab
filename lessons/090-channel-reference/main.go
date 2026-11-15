package main

import "fmt"

func main() {
	// Assignment copies a channel reference; it does not allocate another buffer.
	a := make(chan int, 1)
	b := a

	// The capacity-one buffer has room, so this send does not block.
	b <- 7
	// With no concurrent activity, both references observe the same queued value.
	// Allocating a separate channel for b instead would leave a empty.
	fmt.Println(len(a), len(b))
	// b contains 7 in either case, so this receive does not block.
	fmt.Println(<-b)
}
