package main

import (
	"context"
	"sync"
)

const receiveCount = 1

type producerResult struct {
	received int
	closed   bool
	finished bool
}

func cancelProducer() producerResult {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	out := make(chan int)
	var wg sync.WaitGroup
	var finished bool

	wg.Add(1)
	go func() {
		defer wg.Done()
		defer func() {
			// Only the producer closes its output, on either return path.
			close(out)
			finished = true
		}()
		for item := 1; item <= 2; item++ {
			select {
			case out <- item:
			case <-ctx.Done():
				return
			}
		}
	}()

	var result producerResult
	for i := 0; i < receiveCount; i++ {
		<-out
		result.received++
	}
	// No further receiver exists before Wait; cancellation releases the send.
	cancel()
	// CancelFunc requests exit; Wait establishes completion and safe reads.
	wg.Wait()
	result.finished = finished

	// Drain only after joining, so draining cannot enable another send.
	for range out {
		result.received++
	}
	_, ok := <-out
	result.closed = !ok
	return result
}

func main() {
	cancelProducer()
}
