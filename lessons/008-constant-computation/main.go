package main

import "fmt"

func main() {
	// Untyped numeric constants compute exactly before a storage type is needed.
	// Spec: Constants, Representability, Variable declarations.
	// Using var instead defaults k to int, which cannot represent this initializer.
	// Constant arithmetic promises neither unlimited runtime integers nor compiler resources.
	const k = 100000000000000000000
	fmt.Println(k - k + 1)
}
