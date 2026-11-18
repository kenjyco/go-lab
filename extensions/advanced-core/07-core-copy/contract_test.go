package corecontract

import (
	"errors"
	"strings"
	"testing"
)

type limitedWriter struct {
	limit    int
	dst      []byte
	sentinel error
}

func (w *limitedWriter) Write(p []byte) (int, error) {
	n := min(len(p), w.limit-len(w.dst))
	w.dst = append(w.dst, p[:n]...)
	if n < len(p) {
		return n, w.sentinel
	}
	return n, nil
}

func TestCopyContract(t *testing.T) {
	sentinel := errors.New("limit reached")
	limit := 3
	dst := &limitedWriter{limit: limit, sentinel: sentinel}
	src := strings.NewReader("abc")

	wantWritten := int64(3)
	wantDestination := "abc"
	wantSentinel := false

	written, err := copyStream(dst, src)
	if written != wantWritten {
		t.Errorf("written = %d, want %d", written, wantWritten)
	}
	if got := string(dst.dst); got != wantDestination {
		t.Errorf("destination = %q, want %q", got, wantDestination)
	}
	if wantSentinel && err == nil {
		t.Error("copy error is nil, want non-nil")
	}
	if !wantSentinel && err != nil {
		t.Errorf("copy error = %v, want nil", err)
	}
	if got := errors.Is(err, sentinel); got != wantSentinel {
		t.Errorf("errors.Is(err, sentinel) = %t, want %t", got, wantSentinel)
	}
}
