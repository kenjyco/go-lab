package main

import "fmt"

// Spec: Declarations and scope; Assignment statements.
// The outer n is an int initialized to 2; the inner declaration creates
// a distinct int n initialized to 5, shadowing the outer n inside the block.
// Replacing the inner declaration with n = 5 assigns the visible outer n:
// the baseline prints 5 then 2; that variation prints 5 then 5.
func main() {
	var n = 2
	{
		var n = 5
		fmt.Println(n)
	}
	fmt.Println(n)
}
