package main

import "fmt"

func main() {
	// Spec: String literals; String concatenation. For strings, + concatenates
	// byte sequences: "a" followed by "b" produces "ab".
	// Composing text is a useful consequence, not a historical design claim;
	// no numeric conversion or indexing is involved.
	// fmt.Println adds a newline: predict stdout "ab\n" and exit 0.
	// In a disposable copy, change only "b" to "c": predict "ac\n", exit 0.
	// These predictions follow language rules and the library contract;
	// replay observations are separate evidence, not implementation details.
	fmt.Println("a" + "b")
}
