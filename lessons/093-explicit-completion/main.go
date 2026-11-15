package main

import "sync"

func completion() (int, int) {
	values := make(chan int)
	finished := 0
	// A used WaitGroup must not be copied; the closure shares this one.
	var wg sync.WaitGroup
	// Register the task before launching it.
	wg.Add(1)
	go func() {
		defer wg.Done()
		values <- 7
		finished = 1
	}()

	// Receiving proves communication, not completion of post-send work.
	value := <-values
	// Done synchronizes before the Wait return it unblocks.
	wg.Wait()
	// Read shared state only after that completion boundary.
	return value, finished
}

func main() {
	completion()
}
