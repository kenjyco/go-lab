package main

import "fmt"

func main() {
	ch := make(chan int, 1)
	ch <- 7

	// A buffered send needs space; a receive needs a value or closure.
	// Default runs only when no communication case can proceed.
	// Multiple ready cases would not have source-order priority.
	select {
	case ch <- 8:
		fmt.Println("sent")
	default:
		fmt.Println("full")
	}

	// len counts queued values. Only this goroutine accesses the channel,
	// so this snapshot bounds a stable drain for either capacity.
	queued := len(ch)
	for i := 0; i < queued; i++ {
		<-ch
	}
}
