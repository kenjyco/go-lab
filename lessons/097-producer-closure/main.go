package main

import "sync"

const productionCount = 2

func producerClosure() (total, count int) {
	values := make(chan int, 2)
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		for value := 1; value <= productionCount; value++ {
			values <- value
		}
		// The sole producer owns closure; the receiver never closes this channel.
		close(values)
	}()

	// Closing preserves buffered values; range ends only after closure and drain.
	for value := range values {
		total += value
		count++
	}
	// Range termination is not a join; Wait separately establishes task completion.
	wg.Wait()
	return total, count
}

func main() {
	producerClosure()
}
