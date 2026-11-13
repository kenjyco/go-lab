package main

import "fmt"

func main() {
	a := [2]int{2, 3}
	// Spec: For statements gives v a copied int, not an alias to a[i].
	for i, v := range a {
		_ = i
		// Assigning v changes only the copy; assigning a[i] targets array storage.
		v = 9
		fmt.Println(v)
	}
	// Spec: Assignment statements; the array elements remain unchanged here.
	fmt.Println(a[0], a[1])
}
