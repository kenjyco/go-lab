package main

import "fmt"

func main() {
	// An unbuffered send needs a matching receiver for the transfer.
	values := make(chan int)
	go func() {
		values <- 7
	}()

	// Receipt establishes communication, not the worker's subsequent return.
	// The printed value alone reveals no scheduling order.
	fmt.Println(<-values)
}
