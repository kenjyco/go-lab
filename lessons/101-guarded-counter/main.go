package main

import (
	"fmt"
	"sync"
)

const perWorker = 1000

func guardedCounter() int {
	var mu sync.Mutex
	var wg sync.WaitGroup
	var count int

	// Closures share these variables; never copy an in-use mutex or WaitGroup.
	increment := func() {
		mu.Lock()
		// Unlock on each helper return, including any later early return,
		// rather than accumulating defers in the worker's loop.
		defer mu.Unlock()
		// Protect the whole read-modify-write, not just its individual accesses.
		count++
	}

	for worker := 0; worker < 2; worker++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < perWorker; i++ {
				increment()
			}
		}()
	}

	// Wait joins the workers; the mutex separately excludes overlapping updates.
	wg.Wait()
	// The final read follows the same locking protocol as every update.
	mu.Lock()
	defer mu.Unlock()
	return count
}

func main() {
	fmt.Println(guardedCounter())
}
