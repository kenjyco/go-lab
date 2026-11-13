package main

import "fmt"

func main() {
	// Spec: Appending to and copying slices — sufficient capacity reuses backing storage.
	// append returns an extended descriptor; a keeps its original length.
	a := make([]int, 1, 2)
	b := append(a, 7)
	// Spec: Slice expressions — reslicing up to capacity exposes the appended element.
	fmt.Println(len(a), len(b), a[:2][1])
}
