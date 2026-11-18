package corecontract

import (
	"errors"
	"io"
)

var errReadAttemptLimit = errors.New("core-read: read attempt limit reached")

func collect(r io.Reader) ([]byte, error) {
	p := make([]byte, 4)
	result := make([]byte, 0, 3)
	for range 4 {
		n, err := r.Read(p)
		result = append(result, p[:n]...)
		if err == io.EOF {
			return result, nil
		}
		if err != nil {
			return result, err
		}
		if n == 0 {
			return result, io.ErrNoProgress
		}
	}
	return result, errReadAttemptLimit
}
