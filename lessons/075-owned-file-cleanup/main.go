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

// Ownership is a caller/helper convention: this helper is the sole closer.
// Explicit Close, not garbage collection, is the release protocol.
func useOwned(f *os.File, early bool, state *cleanupState) {
	// Go runs this closure on both ordinary return paths, before the caller resumes.
	// Captured pointers reach the same file and caller-owned state; no named results.
	defer func() {
		state.calls++
		state.err = f.Close()
	}()
	if early {
		fmt.Println("early")
		return
	}
	fmt.Println("normal")
}

func main() {
	// os.Open opens read-only; this fixture path is relative to the repository root.
	// Check acquisition before transferring ownership or registering cleanup.
	f, err := os.Open("lessons/075-owned-file-cleanup/fixture.txt")
	if err != nil {
		fmt.Println("open failed", err)
		return
	}

	early := false
	state := cleanupState{}
	useOwned(f, early, &state)
	// Report the actual Close error (nil means success), not just the call count.
	fmt.Println("close", state.err == nil, state.calls)
	// Retain f only to verify closure, never to close it again. The os contract
	// makes Read after Close fail; errors.Is classifies ErrClosed through wrapping.
	// Library references: os.Open, File.Read, File.Close, os.ErrClosed, errors.Is;
	// implementation references: $GOROOT/src/os/file.go and os/file_posix.go.
	buf := make([]byte, 1)
	_, err = f.Read(buf)
	fmt.Println("closed", errors.Is(err, os.ErrClosed))
}
