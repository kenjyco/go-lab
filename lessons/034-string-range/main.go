package main

import "fmt"

func main() {
	// Spec: For statements, range clause: string range yields byte offsets and decoded runes.
	// "éA" has U+00E9 (233) at byte 0 and U+0041 (65) at byte 2.
	// Changing only to "Aé" yields 0 65, then 1 233.
	for i, r := range "éA" {
		fmt.Println(i, r)
	}
}
