package calc

// Double returns twice n. Its uppercase initial makes it exported.
func Double(n int) int {
	return double(n)
}

// double exists within calc but is not accessible from another package.
func double(n int) int {
	return n * 2
}
