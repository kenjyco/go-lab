package main

import "fmt"

func main() {
	// Capacity one lets this goroutine send before receiving; no worker needs joining.
	ch := make(chan int, 1)
	ch <- 0
	close(ch)

	// Closing preserves buffered values: ok reports an actual element, even zero.
	value, ok := <-ch
	fmt.Println(value, ok)

	// Once closed and drained, receive returns the element type's zero and false.
	// The value alone cannot distinguish this from a sent zero.
	value, ok = <-ch
	fmt.Println(value, ok)
}
