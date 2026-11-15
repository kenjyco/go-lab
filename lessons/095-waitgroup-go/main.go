package main

import "sync"

func waitGroupResult() int {
	var wg sync.WaitGroup // A WaitGroup must not be copied after first use.
	var result int

	// Register before launch, so Wait cannot miss the task.
	// The controlled replacement, wg.Go, combines launch and tracking;
	// on an empty group it must precede Wait, and its function must not panic.
	wg.Add(1)
	go func() {
		defer wg.Done()
		result = 7
	}()

	// Done synchronizes before the Wait return it unblocks. With Go,
	// the function's return supplies that synchronization instead.
	wg.Wait()
	return result
}

func main() {
	waitGroupResult()
}
