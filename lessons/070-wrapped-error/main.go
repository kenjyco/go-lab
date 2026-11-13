package main

import (
	"errors"
	"fmt"
)

func main() {
	// fmt.Errorf's %w contract preserves an inspectable link to the sentinel;
	// %v formats the same text but creates no wrapping relationship.
	// The wrapper is not equal to the sentinel; errors.Is follows the link.
	// Identify failures by identity inspection, not error-message equality.
	// References: fmt.Errorf, errors.Is; $GOROOT/src/errors/wrap.go.
	sentinel := errors.New("unavailable")
	wrapped := fmt.Errorf("read: %w", sentinel)
	fmt.Println(wrapped == sentinel, errors.Is(wrapped, sentinel))
}
