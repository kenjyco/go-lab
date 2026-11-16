package main

import (
	"errors"
	"os"
	"testing"
)

func TestCancelResource(t *testing.T) {
	result := cancelResource()
	if result.openErr != nil {
		t.Fatalf("acquisition failed: %v", result.openErr)
	}
	if result.received != receiveCount {
		t.Errorf("received = %d, want %d", result.received, receiveCount)
	}
	if !result.outputClosed {
		t.Error("output is not closed")
	}
	if result.closeCalls != 1 {
		t.Errorf("close calls = %d, want 1", result.closeCalls)
	}
	if result.closeErr != nil {
		t.Errorf("close failed: %v", result.closeErr)
	}
	if !errors.Is(result.readErr, os.ErrClosed) {
		t.Errorf("post-close read error = %v, want os.ErrClosed", result.readErr)
	}
}
