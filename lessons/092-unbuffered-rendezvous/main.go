package main

import "fmt"

func main() {
	// An unbuffered send needs a matching receiver for the transfer.
	// With capacity one, a send can proceed while buffer space is available.
	values := make(chan int)
	go func() {
		values <- 7
	}()

	// Receipt establishes communication, not the worker's subsequent return.
	// The printed value alone reveals no scheduling order.
	fmt.Println(<-values)
}
