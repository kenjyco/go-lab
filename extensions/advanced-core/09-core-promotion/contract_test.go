package corecontract

import "testing"

func TestPromotedMethods(t *testing.T) {
	outer := ValueOuter{Counter: Counter{N: 2}}
	pointed := PointerOuter{Counter: &Counter{N: 2}}

	var valueReader interface{ Value() int } = outer
	var valuePointerReader interface{ Value() int } = &outer
	var pointerReader interface{ Value() int } = pointed
	var pointerPointerReader interface{ Value() int } = &pointed

	for _, tc := range []struct {
		name   string
		reader interface{ Value() int }
	}{
		{"ValueOuter", valueReader},
		{"*ValueOuter", valuePointerReader},
		{"PointerOuter", pointerReader},
		{"*PointerOuter", pointerPointerReader},
	} {
		if got, want := tc.reader.Value(), 2; got != want {
			t.Errorf("%s.Value() before increment = %d, want %d", tc.name, got, want)
		}
	}

	var incrementer interface{ Inc() } = &outer
	var pointedIncrementer interface{ Inc() } = pointed
	var pointerIncrementer interface{ Inc() } = &pointed
	_ = pointerIncrementer

	incrementer.Inc()
	pointedIncrementer.Inc()

	if got, want := outer.N, 3; got != want {
		t.Errorf("outer.N = %d, want %d", got, want)
	}
	if got, want := outer.Value(), 3; got != want {
		t.Errorf("outer.Value() = %d, want %d", got, want)
	}
	if got, want := pointed.N, 3; got != want {
		t.Errorf("pointed.N = %d, want %d", got, want)
	}
	if got, want := pointed.Value(), 3; got != want {
		t.Errorf("pointed.Value() = %d, want %d", got, want)
	}
}
