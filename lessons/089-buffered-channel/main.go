package main

import "fmt"

func main() {
	// chan int carries integers; make creates a channel with one buffer slot.
	ch := make(chan int, 1)
	// The empty buffer lets this send complete before any receive.
	// An unbuffered channel would require a receiver ready to communicate.
	ch <- 7
	// Receive the buffered value in the same goroutine; no helper is needed.
	n := <-ch
	fmt.Println(n)
}
