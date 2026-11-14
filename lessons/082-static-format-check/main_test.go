package main

// Example checks output by executing main, unlike vet's static format check.
// The default go test vet check can reject a mismatch before Example runs.
func Example() {
	main()
	// Output:
	// 2
}
