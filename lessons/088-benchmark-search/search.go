package search

// Index returns the first index equal to target, or -1 if none matches.
// Before each comparison, no earlier element has matched.
// comparable permits equality; interface values with non-comparable dynamic
// values can still panic when compared.
func Index[T comparable](values []T, target T) int {
	for i, value := range values {
		if value == target {
			return i
		}
	}
	return -1
}
