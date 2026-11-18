package corecontract

import "testing"

func TestTypeSwitch(t *testing.T) {
	inputs := []any{int(7), "go", nil}
	want := []result{
		{label: "int", number: 7, text: "", pointerNil: false},
		{label: "string", number: 0, text: "go", pointerNil: false},
		{label: "nil-interface", number: 0, text: "", pointerNil: false},
	}
	if len(inputs) != len(want) {
		t.Fatalf("table length mismatch: got %d inputs, want %d", len(inputs), len(want))
	}
	for i, input := range inputs {
		if got := classify(input); got != want[i] {
			t.Errorf("classify input[%d]: got %+v, want %+v", i, got, want[i])
		}
	}
}
