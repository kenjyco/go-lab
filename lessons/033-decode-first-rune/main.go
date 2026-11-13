package main

import (
	"fmt"
	"unicode/utf8"
)

func main() {
	// DecodeRuneInString returns the first code point and its byte width.
	// 'é' is U+00E9 (233), encoded in two bytes; Println prints r numerically.
	// An invalid leading encoding returns RuneError, width 1; empty input returns RuneError, width 0.
	r, width := utf8.DecodeRuneInString("éA")
	fmt.Println(r, width)
}
