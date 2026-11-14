package main

// Numbers is a defined slice type, not an alias; both searches accept it.
type Numbers []int

// Index returns the first equal element's index, or -1 if none matches.
// comparable permits ==; interface values with non-comparable dynamic values
// can still panic during comparison.
func Index[T comparable](s []T, target T) int {
	for i, v := range s {
		if v == target {
			return i
		}
	}
	return -1
}

func main() {}
