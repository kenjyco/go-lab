package main

import (
	"fmt"
	"unicode/utf8"
)

// byte aliases uint8; rune aliases int32. len counts bytes; RuneCountInString counts runes.
// UTF-8 is variable-width: "go" has 2 bytes and 2 runes; "é" has 2 bytes and 1 rune.
// Rune counts need not match user-perceived characters; strings need not be valid UTF-8.
func main() {
	s := "go"
	fmt.Println(len(s), utf8.RuneCountInString(s))
}
