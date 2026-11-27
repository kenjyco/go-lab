package main

import (
	"fmt"
	"unicode/utf8"
)

// len counts bytes. RuneCountInString also counts invalid bytes as individual runes.
// A rune count can differ from the number of characters a reader sees.
func main() {
	s := "go"
	fmt.Println(len(s), utf8.RuneCountInString(s))
}
