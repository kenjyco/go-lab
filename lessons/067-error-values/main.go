package main

import (
	"errors"
	"fmt"
)

// The built-in error interface requires Error() string (spec: Errors, Interface types).
// errors.New returns an error whose text is the supplied string; see its library
// contract and $GOROOT/src/errors/errors.go, not a required concrete representation.
func nonnegative(n int) (int, error) {
	if n < 0 {
		return 0, errors.New("negative input")
	}
	// Literal nil returns a nil error interface for success: no dynamic type or value.
	// A typed nil pointer stored in error would retain its type and compare non-nil.
	return n, nil
}

func main() {
	// Results initialize n and err in order. An error is a value, not an exception;
	// the caller chooses the branch. Input -2 returns 0 and a non-nil error.
	n, err := nonnegative(2)
	if err != nil {
		fmt.Println(err)
		return
	}
	// Input 2 returns (2, nil), so only this print runs. The error branch prints
	// "negative input" and returns normally instead; both paths exit successfully.
	// Println uses the error's Error text; its own (byte count, error) results
	// are discarded when the call is used as a statement.
	fmt.Println(n)
}
