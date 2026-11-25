package main

import "fmt"

func main() {
	var n = 2
	{
		var n = 5
		fmt.Println(n)
	}
	fmt.Println(n)
}
