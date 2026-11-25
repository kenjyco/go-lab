package main

import "fmt"

func main() {
	for i, r := range "éA" {
		fmt.Println(i, r)
	}
}
