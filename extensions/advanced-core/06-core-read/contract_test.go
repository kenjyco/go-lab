package corecontract

import (
	"io"
	"slices"
	"testing"
)

type scriptedReader struct {
	offset      int
	eofWithLast bool
}

func (r *scriptedReader) Read(p []byte) (int, error) {
	const payload = "abc"
	remaining := len(payload) - r.offset
	if remaining == 0 {
		return 0, io.EOF
	}
	if len(p) == 0 {
		return 0, nil
	}
	size := min(2, len(p), remaining)
	n := copy(p, payload[r.offset:r.offset+size])
	r.offset += n
	if r.eofWithLast && r.offset == len(payload) {
		return n, io.EOF
	}
	return n, nil
}

type readResult struct {
	n   int
	err error
}

type tracingReader struct {
	reader io.Reader
	trace  []readResult
}

func (r *tracingReader) Read(p []byte) (int, error) {
	n, err := r.reader.Read(p)
	r.trace = append(r.trace, readResult{n, err})
	return n, err
}

func TestReaderContract(t *testing.T) {
	script := &scriptedReader{eofWithLast: false}
	reader := &tracingReader{reader: script}
	got, err := collect(reader)

	if want := "abc"; string(got) != want {
		t.Errorf("collected bytes = %q; want %q", got, want)
	}
	if err != nil {
		t.Errorf("collection error = %v; want nil", err)
	}
	wantTrace := []readResult{{2, nil}, {1, nil}, {0, io.EOF}}
	if !slices.Equal(reader.trace, wantTrace) {
		t.Errorf("read trace = %v; want %v", reader.trace, wantTrace)
	}
}
