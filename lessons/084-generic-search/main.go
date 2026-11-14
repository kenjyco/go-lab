package main

// Index returns the first matching index, or -1 if no element matches.
// T is a type parameter; comparable permits == on elements of that type.
// Equality is the shared operation, so int and string need no separate searches.
func Index[T comparable](values []T, target T) int {
	for i, value := range values {
		// No earlier element matched; returning here preserves the first match.
		if value == target {
			return i
		}
	}
	return -1
}

func main() {}
