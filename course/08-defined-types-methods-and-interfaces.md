# Chapter 08 — Defined types, methods, and interfaces

[Course index](README.md) · Previous: [Maps, structs, pointers, and parameters](07-maps-structs-pointers-and-parameters.md) · Next: [Variadics and error contracts](09-variadics-and-error-contracts.md)

## Prerequisites: keep the copying model

From the previous chapter, recall what happens when you pass a struct or a pointer to a function: copying an integer field gives you a separate integer, but copying a pointer leaves both pointers aimed at the same target. Also recall that an untyped constant can initialize a variable of a type that can represent it. Assigning an already typed value is a different question.

We'll use those ideas to read methods and interfaces. First ask whether two type names refer to the same type. Then ask which methods a type supplies. Finally, when a value goes into an interface, track exactly what was copied. That last step will help explain why two comparisons with `nil` can disagree.

## Replay discipline

Use Go 1.27 or newer. Run each command from the repository root containing `go.mod`. The excerpts omit the package declaration and import; each lesson links to its complete file.

Predict before running. To try an alternative, use a [disposable practice checkout](README.md#create-a-disposable-practice-checkout). Replace the marked line at that one location in the copy, then rerun the same command from the root of that copy. Start each activity with the original source. If the compiler rejects an edit, none of the program's print statements execute; diagnostics below omit source coordinates.

## 1. Naming a type is not always creating a type

In [a type alias](../lessons/057-defined-type-alias/main.go), the `=` in `type Count = int` gives `int` another name. Look at where the program uses a literal and where it uses a variable.

```go
type Count = int

func main() {
	var c Count = 2
	var n int = c
	fmt.Println(n)
}
```

**Question** Can `n` take its initial value from `c` without an explicit conversion? If so, what does the program print?

```sh
go run ./lessons/057-defined-type-alias/main.go
```

**Original output**

```text
2
```

**Answer** Yes. `Count` and `int` are two names for the same type here, so the initializer for `n` copies the integer value of `c` directly.

**Try it.** Remove only the `=` from the type declaration.

**Original line**
```go
type Count = int
```

**Replacement line**
```go
type Count  int
```

**Question** With the new declaration, which of the two variable initializers, if either, will the compiler reject?

**Compiler diagnostic after the edit**

```text
cannot use c (variable of int type Count) as int value in variable declaration
```

**Answer** `type Count int` defines a distinct type whose underlying type is `int`. The untyped constant `2` still fits in `Count`, so the declaration of `c` is valid. But `c` is a typed variable, not an untyped constant, and two distinct defined types do not become interchangeable just because they share an underlying type. An explicit `int(c)` would convert the value, but the edit leaves that assignment untouched. This is a type-identity issue, not a storage-sharing issue.

## 2. A receiver is another value received by a call

### A value receiver changes its local copy

In [the value-receiver `Inc` method](../lessons/058-value-receiver/main.go), `Count{N: 2}` constructs a struct with its integer field `N` set to 2. The `(c Count)` before the method name declares the receiver, a named input supplied by the expression before the dot in `original.Inc()`. The `Count` after `Inc()` is the result type. The statement `c.N++` adds one to the field; `return c` returns the resulting struct.

```go
type Count struct{ N int }

// Inc belongs to Count's method set; (c Count) declares its value receiver.
// Calls copy the receiver value into c, just as for a parameter (Spec: Method
// declarations; Calls; Method sets). References in a copied receiver could
// still reach shared storage: a value receiver does not imply immutability.
func (c Count) Inc() Count {
	c.N++
	return c
}

func main() {
	original := Count{N: 2}
	result := original.Inc()
	fmt.Println(original.N, result.N)
}
```

**Question** After the call returns, what values will the print read from `original.N` and `result.N`, in that order?

```sh
go run ./lessons/058-value-receiver/main.go
```

**Original output**

```text
2 3
```

**Answer** The call copies `original`, including its field value 2, into `c`. The increment changes `c.N` to 3, and the returned struct supplies the value of `result`. Nothing writes to `original.N`.

**Try it.** Change the starting field value, leaving the method and call alone.

**Original line**
```go
	original := Count{N: 2}
```

**Replacement line**
```go
	original := Count{N: 5}
```

**Question** What field value does `c` receive now, and what pair of values will be printed after the method returns?

**Output after the edit**

```text
5 6
```

**Answer** `c` receives a copy with `N` equal to 5. The increment still operates on that copy, so only the returned field is 6. A value receiver does not guarantee immutability: a copied receiver with a pointer or another reference-containing field could still reach shared storage.

### A pointer receiver reaches the original target

In [the pointer-receiver `Inc` method](../lessons/059-pointer-receiver/main.go), `(c *Count)` declares a receiver of pointer type. The caller takes the address of its own `c` with `&c` and uses that pointer for the call. Inside the method, `c.N` selects the field of the pointed-to struct, just as `(*c).N` would. Unlike the previous `Inc`, this one returns no value.

```go
type Count struct{ N int }

// Spec: Method declarations, Selectors, Calls. The receiver gets a pointer
// value; c.N selects (*c).N, so Inc modifies the pointed-to Count, not a copy.
func (c *Count) Inc() { c.N++ }

func main() {
	c := Count{N: 2}
	// Pass &c explicitly; implicit address-taking is outside this example.
	(&c).Inc()
	fmt.Println(c.N)
}
```

**Question** The call copies a pointer into its receiver. What field value will `main` read after the call?

```sh
go run ./lessons/059-pointer-receiver/main.go
```

**Original output**

```text
3
```

**Answer** The copied pointer still points at the caller's `Count`. The increment writes to that struct's `N`, which is the same field the print reads.

**Try it.** Change only the starting field value in `main`.

**Original line**
```go
	c := Count{N: 2}
```

**Replacement line**
```go
	c := Count{N: 5}
```

**Question** What will the final print show, and where does the increment happen if there's no returned struct?

**Output after the edit**

```text
6
```

**Answer** The pointer still leads to the caller's struct, so the method increments its field from 5 to 6 in place. The earlier program returned an incremented struct copy; this one modifies the target through a copied pointer and returns nothing. Neither program tests what happens with a nil receiver or compares the performance of the two receiver styles.

## 3. Method sets answer interface assignment questions

In [the `interface{ Inc() }` assignment](../lessons/060-interface-method-set/main.go), `interface{ Inc() }` is an interface type requiring a method named `Inc` with no parameters and no results. A concrete type satisfies that requirement if its [method set](https://go.dev/ref/spec#Method_sets) contains the method with the right signature; it doesn't need an explicit implementation declaration. Here the initializer is `&c`, an expression of type `*Count`.

```go
type Count struct{ N int }

// Inc receives a pointer and mutates the Count it points to.
func (c *Count) Inc() { c.N++ }

func main() {
	c := Count{N: 2}
	var i interface{ Inc() } = &c
	i.Inc()
	fmt.Println(c.N)
}
```

**Question** Does `&c` supply the required method? If the call through `i` runs, what does the print read from `c.N`?

```sh
go run ./lessons/060-interface-method-set/main.go
```

**Original output**

```text
3
```

**Answer** `*Count` has `Inc` in its method set. The interface holds a copy of the pointer, so `i.Inc()` uses that pointer to update the caller's struct.

**Try it.** Use the struct value itself as the interface initializer.

**Original line**
```go
	var i interface{ Inc() } = &c
```

**Replacement line**
```go
	var i interface{ Inc() } = c
```

**Question** At the declaration of `i`, which type must supply `Inc` now? Will execution reach the print?

**Compiler diagnostic after the edit**

```text
cannot use c (variable of struct type Count) as interface{Inc()} value in variable declaration: Count does not implement interface{Inc()} (method Inc has pointer receiver)
```

**Answer** The initializer now has type `Count`, whose method set doesn't contain the pointer-receiver `Inc`. Go checks interface satisfaction at the assignment; it neither inserts `&` nor waits until `i.Inc()` runs to look for a missing method.

### Why a direct call can still work

Compare that rejected assignment with [the addressable `c.Inc()` call](../lessons/061-addressable-method-call/main.go). This time there is no interface variable: the program calls `Inc` directly on `c`. A variable such as `c` is *addressable*, meaning its address can be taken.

**Type declaration**

```go
type Count struct{ N int }
```

**Method and `main`**

```go
func (c *Count) Inc() { c.N++ }

func main() {
	c := Count{N: 2}
	c.Inc()
	fmt.Println(c.N)
}
```

**Question** The preceding example couldn't put `c` into `interface{ Inc() }`. Is the direct call `c.Inc()` rejected too, or does the program reach the print? If it prints, what value do you expect?

```sh
go run ./lessons/061-addressable-method-call/main.go
```

**Original output**

```text
3
```

**Answer** For a [method call](https://go.dev/ref/spec#Calls) on an addressable value, Go can take its address implicitly when the pointer's method set supplies the method. Here `c.Inc()` means `(&c).Inc()`, so the call increments `c.N`.

**Try it.** Make the address-taking explicit at the call site.

**Original line**
```go
	c.Inc()
```

**Replacement line**
```go
	(&c).Inc()
```

**Question** Which storage does the explicit call update, and will the final print distinguish the two calls?

**Output after the edit**

```text
3
```

**Answer** Both calls supply a pointer to the same variable, so each run increments that variable's field exactly once. This shorthand applies to addressable values, not just any expression. And it does not add `Inc` to `Count`'s method set.

| Question | What Go checks in these examples |
| --- | --- |
| Can `c.Inc()` make a direct call? | `c` is addressable, and `*Count` has `Inc`, so the call can use `&c`. |
| Can `c` initialize `interface{ Inc() }`? | `Count` itself must have `Inc` in its method set. It doesn't. |

## 4. An interface is not automatically a live view

In [`Value` through an interface](../lessons/062-interface-payload/main.go), `interface{ Value() int }` requires a no-argument method returning `int`. This time the method has a value receiver, so both `Count` and `*Count` have it in their method sets. To trace an interface, track its *dynamic type* (the concrete type of the value it holds) and its *dynamic value*. That's a way to reason about the program, not a claim about its memory layout.

```go
type Count struct{ N int }

// Value receives a copy; both Count and *Count have this method in their method sets.
func (c Count) Value() int { return c.N }

func main() {
	original := Count{N: 2}
	var i interface{ Value() int } = original
	original.N = 9
	fmt.Println(i.Value())
}
```

**Question** The assignment to `i` comes before the write to `original.N`, but the method call comes after it. What value does the call read?

```sh
go run ./lessons/062-interface-payload/main.go
```

**Original output**

```text
2
```

**Answer** The interface receives a copy of the `Count` struct when it is initialized. The later write changes `original`, not the copy stored in `i`.

| Step | What happens in `i` | `original.N` |
| --- | --- | --- |
| Initialize `i` from `original` | Dynamic type `Count`; copied struct with `N` equal to 2 | 2 |
| Assign 9 to `original.N` | The stored struct still has `N` equal to 2 | 9 |
| Call `i.Value()` | The receiver gets the stored struct's value and returns 2 | 9 |

**Try it.** Change what goes into the interface, leaving the method and the later assignment untouched.

**Original line**
```go
	var i interface{ Value() int } = original
```

**Replacement line**
```go
	var i interface{ Value() int } = &original
```

**Question** What will `i` hold before the write to `original.N`, and what will the value receiver get when the call finally happens?

**Output after the edit**

```text
9
```

**Answer** The dynamic type is now `*Count`, and the copied value is a pointer to `original`. At call time, the value receiver gets a struct copy from that target, whose field is already 9. Both runs copy a value into the interface, but one copies the struct and the other copies a pointer. Assignment to an interface neither recursively clones the data reachable through pointers nor automatically tracks the source variable.

## 5. Nil pointer payload versus nil interface

In [the typed-nil `*T` payload](../lessons/063-typed-nil-interface/main.go), `struct{}` defines the underlying struct with no fields, and `var p *T` declares a pointer with no explicit initializer. `*T` supplies `M()`, so it can be assigned to `interface{ M() }`. The print compares the pointer and the interface separately; it does not call `M`.

```go
type T struct{}

// *T's method set satisfies interface{ M() }; no method call is needed.
func (p *T) M() {}

func main() {
	var p *T
	var i interface{ M() } = p
	fmt.Println(p == nil, i == nil)
}
```

**Question** What will each comparison print, in order? Does the assignment preserve everything relevant to the first comparison, or does the interface retain something more?

```sh
go run ./lessons/063-typed-nil-interface/main.go
```

**Original output**

```text
true false
```

**Answer** The zero value of `*T` is a nil pointer, so `p == nil` is true. Assigning `p` to `i` gives the interface dynamic type `*T` and a nil pointer as its dynamic value. The interface itself isn't nil: a nil interface has neither a dynamic type nor a dynamic value.

**Try it.** Initialize the interface with `nil` directly instead of taking its value from `p`.

**Original line**
```go
	var i interface{ M() } = p
```

**Replacement line**
```go
	var i interface{ M() } = nil
```

**Question** Which comparisons, if any, change when `i` no longer takes its initial value from `p`?

**Output after the edit**

```text
true true
```

**Answer** `p` is unchanged. `i` now has neither a dynamic type nor a dynamic value, so its comparison is also true. Neither run calls a method or panics. Whether a particular method can run safely with a nil pointer receiver depends on its body, not just on whether the pointer type satisfies an interface. This distinction matters when a function returns an `error`, which is itself an interface.

## Comprehension checks

**Question 1.** In [a type alias](../lessons/057-defined-type-alias/main.go), why does removing `=` make the assignment from `c` invalid without making the initialization from `2` invalid?

**Answer 1.** The untyped constant `2` is representable in the newly defined type. The variable `c` already has that distinct type; its numeric contents do not make it assignable to `int`.

**Question 2.** Does a successful `c.Inc()` prove that `Count` satisfies `interface{ Inc() }`? Compare [the `interface{ Inc() }` assignment](../lessons/060-interface-method-set/main.go) with [the addressable `c.Inc()` call](../lessons/061-addressable-method-call/main.go).

**Answer 2.** No. The direct call can implicitly take the address of `c`. Interface satisfaction checks the method set of the type being assigned. The pointer-receiver method belongs to `*Count`'s method set, not `Count`'s.

**Question 3.** In [`Value` through an interface](../lessons/062-interface-payload/main.go), how can the same value-receiver method return 2 in one run and 9 in the other?

**Answer 3.** One interface holds a struct copied before the write to `original.N`. The other holds a pointer to the updated struct, so the value receiver copies that target at call time, after the write.

**Question 4.** In [the typed-nil `*T` payload](../lessons/063-typed-nil-interface/main.go), what does `i != nil` establish, and what does it leave unknown about the pointer?

**Answer 4.** It establishes that `i` isn't a nil interface, not that its dynamic pointer is non-nil. The example demonstrates that distinction without a method call or panic.

In the next chapter, keep asking the same three questions: what is the type, what methods does it supply, and what value was copied?
