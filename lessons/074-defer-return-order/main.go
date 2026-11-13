package main

import (
	"fmt"
)

func main() {
	// Spec: Defer statements; Return statements. Arguments are evaluated now;
	// calls run on function return in reverse registration order: 2, then 1.
	// Cleanup can sit next to acquisition, but loop defers accumulate until
	// the surrounding function returns, not until an iteration ends.
	defer fmt.Println(1)
	defer fmt.Println(2)

	// false reaches print 3 and the end of main: 3, 2, 1.
	// Changing only early to true skips print 3 but still runs both defers: 2, 1.
	early := false
	if early {
		return
	}
	fmt.Println(3)
}
