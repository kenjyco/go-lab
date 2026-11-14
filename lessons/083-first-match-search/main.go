package main

// Index returns the earliest matching index, or -1 if target is absent.
// It reads the slice without changing its elements.
func Index(values []int, target int) int {
	for i := 0; i < len(values); i++ {
		// No element before i matched; returning here preserves the first match.
		if values[i] == target {
			return i
		}
	}
	// Exhaustion, including an empty slice, means there was no match.
	return -1
}

func main() {}
