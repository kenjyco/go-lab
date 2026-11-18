package corecontract

import (
	"errors"
	"strconv"
	"testing"
)

func TestWrappedErrorDetail(t *testing.T) {
	_, err := strconv.Atoi("two")
	if err == nil {
		t.Fatal("strconv.Atoi returned a nil error")
	}
	original, originalOK := err.(*strconv.NumError)
	if !originalOK || original == nil {
		t.Fatalf("original *strconv.NumError assertion: detail = %p, ok = %t; want non-nil, true", original, originalOK)
	}
	if original.Num != "two" {
		t.Errorf("original Num = %q, want %q", original.Num, "two")
	}

	wrapped := wrapParseError(err)
	direct, directOK := wrapped.(*strconv.NumError)
	if direct != nil || directOK {
		t.Errorf("direct *strconv.NumError assertion: detail = %p, ok = %t; want nil, false", direct, directOK)
	}

	const wantDetailOK = true
	const wantDetailNil = false
	detail, ok := errors.AsType[*strconv.NumError](wrapped)
	if ok != wantDetailOK {
		t.Errorf("wrapped errors.AsType ok = %t, want %t", ok, wantDetailOK)
	}
	if gotNil := detail == nil; gotNil != wantDetailNil {
		t.Errorf("wrapped errors.AsType detail == nil: got %t, want %t", gotNil, wantDetailNil)
	}
	if ok && detail != nil && detail.Num != "two" {
		t.Errorf("wrapped detail Num = %q, want %q", detail.Num, "two")
	}
}
