package main

import (
	"fmt"
	"sync"
)

func rendezvous() int {
	values := make(chan int)
	var workers sync.WaitGroup
	// Register before launch; keep the used WaitGroup in place, not copied.
	workers.Add(1)
	go func() {
		defer workers.Done()
		// Without go, this send blocks before the caller can reach its receive.
		values <- 7
	}()

	// An unbuffered transfer needs both participants; receipt is not a join.
	value := <-values
	workers.Wait() // Wait joins task completion signaled by the deferred Done.
	return value
}

func main() {
	fmt.Println(rendezvous())
}
