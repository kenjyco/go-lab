package main

import "testing"

func TestProducerClosure(t *testing.T) {
	total, count := producerClosure()
	if total != 3 {
		t.Errorf("total mismatch: got %d", total)
	}
	if count != 2 {
		t.Errorf("count mismatch: got %d", count)
	}
}
