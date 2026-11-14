package main

// Index returns the first matching index, or -1 if target is absent.
// The comparable constraint permits equality in the generic body; any does not.
// An interface holding a non-comparable dynamic value can still panic during
// comparison: comparable is not a universal runtime no-panic guarantee.
func Index[T comparable](values []T, target T) int {
	for i, value := range values {
		if value == target {
			return i
		}
	}
	return -1
}

func main() {}
