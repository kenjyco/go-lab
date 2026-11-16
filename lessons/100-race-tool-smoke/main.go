package main

import "sync"

func raceSmoke() int {
	var result int
	var wg sync.WaitGroup

	// Register before launch; do not copy the WaitGroup after use.
	wg.Add(1)
	go func() {
		defer wg.Done()
		result = 7
	}()

	// Done synchronizes with Wait's return, so the read follows the write.
	wg.Wait()
	return result
}

func main() {
	raceSmoke()
}
