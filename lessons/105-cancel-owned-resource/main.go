package main

import (
	"context"
	"os"
	"sync"
)

const receiveCount = 1

type resourceResult struct {
	received     int
	outputClosed bool
	openErr      error
	closeCalls   int
	closeErr     error
	readErr      error
}

func cancelResource() resourceResult {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	out := make(chan int)
	var wg sync.WaitGroup
	var result resourceResult

	wg.Add(1)
	go func() {
		// Defers run in reverse order: cleanup and output closure precede Done.
		defer wg.Done()
		defer close(out)
		file, err := os.Open("fixture.txt")
		result.openErr = err
		if err != nil {
			// Failed acquisition creates no owned handle to close.
			return
		}
		defer func() {
			// This producer is the sole closer; retain actual cleanup evidence.
			result.closeCalls++
			result.closeErr = file.Close()
			var buffer [1]byte
			_, result.readErr = file.Read(buffer[:])
		}()

		for item := 1; item <= 2; item++ {
			select {
			case out <- item:
			case <-ctx.Done():
				return
			}
		}
	}()

	for i := 0; i < receiveCount; i++ {
		if _, ok := <-out; !ok {
			break
		}
		result.received++
	}
	// Cancellation releases an unmatched send; it does not join the producer.
	cancel()
	wg.Wait()
	// Only after Wait may the controller inspect cleanup evidence and closure.
	_, ok := <-out
	result.outputClosed = !ok
	return result
}

func main() {
	cancelResource()
}
