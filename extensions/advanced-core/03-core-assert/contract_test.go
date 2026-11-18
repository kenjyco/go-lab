package corecontract

import (
	"runtime"
	"testing"
)

func TestAssertionForms(t *testing.T) {
	const wantValue = 7
	const wantOK = true
	const wantSingle = 7
	const wantCompleted = true
	const wantRecoveredNil = true
	const wantTypeAssertionError = false

	got := observeAssertions()
	if got.value != wantValue {
		t.Errorf("comma-ok value: got %d, want %d", got.value, wantValue)
	}
	if got.ok != wantOK {
		t.Errorf("comma-ok status: got %t, want %t", got.ok, wantOK)
	}
	if got.single != wantSingle {
		t.Errorf("single-result value: got %d, want %d", got.single, wantSingle)
	}
	if got.completed != wantCompleted {
		t.Errorf("single-result completion: got %t, want %t", got.completed, wantCompleted)
	}
	if recoveredNil := got.recovered == nil; recoveredNil != wantRecoveredNil {
		t.Errorf("recovered value is nil: got %t, want %t", recoveredNil, wantRecoveredNil)
	}
	if _, isTypeAssertionError := got.recovered.(*runtime.TypeAssertionError); isTypeAssertionError != wantTypeAssertionError {
		t.Errorf("recovered value is a *runtime.TypeAssertionError: got %t, want %t", isTypeAssertionError, wantTypeAssertionError)
	}
}
