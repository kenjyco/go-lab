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

	// Use ok to distinguish an element from the zero value returned after exhaustion.
	value, ok = <-ch
	fmt.Println(value, ok)
}
