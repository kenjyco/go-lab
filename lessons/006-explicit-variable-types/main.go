package main

import "fmt"

// Spec: Types, Variable declarations, Assignability, and Boolean types.
// The declared type governs permitted values and operations: untyped 2 fits
// int8, but is not assignable to bool, whose values are true and false.
// Spec: Numeric types defines widths and operations for signed integers
// int8/int16/int32/int64/int; unsigned uint8/uint16/uint32/uint64/uint/uintptr;
// floats float32/float64; and complex64/complex128. Distinct numeric types
// do not mix implicitly; uintptr does not provide pointer arithmetic.
func main() {
	var n int8 = 2
	fmt.Println(n)
}
