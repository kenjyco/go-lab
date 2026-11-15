package main

import "fmt"

func main() {
	ch := make(chan int, 1)
	// go starts the call concurrently; the worker only sends, then returns.
	go func() {
		ch <- 7
	}()

	// Receiving proves communication, not that the worker has returned.
	fmt.Println(<-ch)
}
