package main

import (
	"errors"
	"fmt"
)

// nonnegative returns a nil error for valid inputs.
func nonnegative(n int) (int, error) {
	if n < 0 {
		return 0, errors.New("negative input")
	}
	// Literal nil returns a nil error interface for success: no dynamic type or value.
	// A typed nil pointer stored in error would retain its type and compare non-nil.
	return n, nil
}

func main() {
	n, err := nonnegative(2)
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(n)
}
