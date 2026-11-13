package main

import "fmt"

// Explicit filenames select both files in this package; -count=1 disables test caching.
// The test harness runs Example and compares its printed output with Output.
func Example() {
	fmt.Println(double(2))
	// Output: 4
}
