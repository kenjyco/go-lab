package main

import (
	"context"
	"errors"
	"fmt"
)

func main() {
	// Background is the root; no values or deadlines are introduced.
	ctx, cancel := context.WithCancel(context.Background())
	// This controller owns cancellation; repeated calls are safe.
	defer cancel()

	// Cancellation closes Done and records a reason; it does not join work.
	// There are no workers here: this select observes only the signal.
	cancel()
	select {
	case <-ctx.Done():
		fmt.Println("cancelled", errors.Is(ctx.Err(), context.Canceled))
	default:
		fmt.Println("pending")
	}
}
