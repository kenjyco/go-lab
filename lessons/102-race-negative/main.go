package main

import "sync"

const perWorker = 1000

type counter struct {
	mu    sync.Mutex
	value int
}

func (c *counter) increment() {
	// Protect the whole read-modify-write; release on each helper return.
	c.mu.Lock()
	defer c.mu.Unlock()
	c.value++
}

func runCounter() int {
	// Share by pointer: neither an in-use mutex nor WaitGroup may be copied.
	c := &counter{}
	var wg sync.WaitGroup
	wg.Add(2)
	for worker := 0; worker < 2; worker++ {
		go func() {
			defer wg.Done()
			for i := 0; i < perWorker; i++ {
				c.increment()
			}
		}()
	}
	wg.Wait()
	// Joining makes this read safe, but does not serialize worker updates.
	// With the guard intact, the joined count is 2*perWorker.
	return c.value
}

func main() {
	runCounter()
}
