package main

import (
	"fmt"
	"unicode/utf8"
)

func main() {
	// An invalid leading encoding returns RuneError, width 1; empty input returns RuneError, width 0.
	r, width := utf8.DecodeRuneInString("éA")
	fmt.Println(r, width)
}
