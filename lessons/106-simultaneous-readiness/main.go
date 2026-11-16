package main

import (
	"context"
	"sync"
)

func readySet() (sendWasNil bool, drained []int) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	cancel()

	out := make(chan int, 1)
	sendCh := out
	sendWasNil = sendCh == nil

	var workers sync.WaitGroup
	workers.Add(1)
	go func() {
		defer workers.Done()
		// The worker alone closes the real output, even if the send operand is nil.
		defer close(out)
		// Cancellation has no priority over a ready send; a nil send is disabled.
		select {
		case <-ctx.Done():
		case sendCh <- 7:
		}
	}()

	// Cancellation requests abandonment; Wait establishes completion after cleanup.
	workers.Wait()
	for value := range out {
		drained = append(drained, value)
	}
	return sendWasNil, drained
}

func main() {
	readySet()
}
