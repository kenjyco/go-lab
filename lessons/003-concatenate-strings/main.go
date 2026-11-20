package main

import "fmt"

func main() {
	// Spec: String literals; String concatenation. For strings, + concatenates
	// byte sequences: "a" followed by "b" produces "ab".
	// Composing text is a useful consequence, not a historical design claim;
	// no numeric conversion or indexing is involved.
	// Println prints ab on one line.
	// Changing "b" to "c" prints ac instead.
	fmt.Println("a" + "b")
}
