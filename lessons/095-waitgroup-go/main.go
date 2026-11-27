package main

import "sync"

func waitGroupResult() int {
	var wg sync.WaitGroup // A WaitGroup must not be copied after first use.
	var result int

	// Register before launch, so Wait cannot miss the task.
	wg.Add(1)
	go func() {
		defer wg.Done()
		result = 7
	}()

	// Done synchronizes before the Wait return it unblocks.
	wg.Wait()
	return result
}

func main() {
	waitGroupResult()
}
