package main

import (
	"errors"
	"fmt"
)

func main() {
	// Callers can use the sentinel to identify this condition across call boundaries.
	sentinel := errors.New("unavailable")
	wrapped := fmt.Errorf("read: %w", sentinel)
	fmt.Println(wrapped == sentinel, errors.Is(wrapped, sentinel))
}
