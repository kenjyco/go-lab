package main

import "testing"

func TestCancelProducer(t *testing.T) {
	got := cancelProducer()
	if got.received != receiveCount {
		t.Errorf("received count = %d, want %d", got.received, receiveCount)
	}
	if !got.closed {
		t.Error("output is not closed after drain")
	}
	if !got.finished {
		t.Error("worker did not complete")
	}
}
