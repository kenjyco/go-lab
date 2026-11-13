package main

import (
	"errors"
	"fmt"
	"os"
)

type cleanupState struct {
	err   error
	calls int
}

func useOwned(f *os.File, state *cleanupState) {
	// After successful transfer, this helper is the sole closer.
	// The deferred closure runs on return and records the actual Close result.
	defer func() {
		state.calls++
		state.err = f.Close()
	}()
}

func main() {
	state := cleanupState{}
	// os.Open opens read-only; fixture.txt contains one line, "sample".
	// The controlled edit changes only the basename to absent missing.txt.
	f, err := os.Open("lessons/076-failed-acquisition/fixture.txt")
	if err != nil {
		// errors.Is recognizes os.ErrNotExist through the open error's wrapping.
		// Other environmental errors are verification failures, not the planned case.
		if !errors.Is(err, os.ErrNotExist) {
			fmt.Println("unexpected open error", err)
			os.Exit(1)
		}
		// Failed acquisition creates no owned resource: do not use or close f.
		fmt.Println("acquired", false)
		fmt.Println("close calls", state.calls)
		return
	}
	// Check success before transferring ownership and registering cleanup.
	fmt.Println("acquired", true)
	useOwned(f, &state)
	if state.err != nil {
		fmt.Println("close failed", state.err)
		os.Exit(1)
	}
	fmt.Println("close calls", state.calls)
}
