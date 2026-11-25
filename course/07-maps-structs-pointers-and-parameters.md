# Chapter 07 — Maps, structs, pointers, and parameters

[Course index](README.md) · Previous: [Arrays, slices, and backing storage](06-arrays-slices-and-backing-storage.md) · Next: [Defined types, methods, and interfaces](08-defined-types-methods-and-interfaces.md)

## Prerequisites and the central question

You should be comfortable with zero values, assignment, multiple results, and function parameters. Recall from the previous chapter that copying a slice descriptor does not copy its backing elements.

When you trace an assignment or a call, ask two questions: **what value gets copied, and what storage can that value still reach?** A struct contains field values. A map value can reach entries, a slice can reach elements, and a pointer can identify a variable. Copying one of these values can leave two ways to reach the same storage. That matters when you write through one of them rather than replace the value itself.

## Replay discipline

Use **Go 1.27 or newer** and run each command from the repository root containing `go.mod`. Predict the original result, then run the command. To try the alternative, use a [disposable practice checkout](README.md#create-a-disposable-practice-checkout). Make only the shown replacement at the same location in that copy, then rerun the same command from its root. Start from the original code for each activity.

Output blocks show what the program prints. For a runtime panic, the chapter quotes the first line of the diagnostic on standard error.

## 1. A value alone cannot establish map presence

In the [map presence program](../lessons/046-map-presence/main.go), `map[string]int` is a map type with comparable string keys and integer elements. The literal lists one key and its value. In `value, ok := m["x"]`, the lookup supplies an integer and a boolean presence result. See the spec’s [Index expressions](https://go.dev/ref/spec#Index_expressions).

```go
	m := map[string]int{"x": 0}
	value, ok := m["x"]
	fmt.Println(value, ok)
```

**Question** What pair will the lookup produce for `"x"`, and what does the boolean tell you about the zero?

```sh
go run ./lessons/046-map-presence/main.go
```

**Original output**

```text
0 true
```

**Answer** The map contains `"x"` with the value `0`. The boolean reports that the key is present, not that the value is nonzero.

**Try it.** Look up a different key without changing the map literal.

**Original line**

```go
	value, ok := m["x"]
```

**Replacement line**

```go
	value, ok := m["y"]
```

**Question** Which result positions, if any, change when the lookup uses `"y"`?

**Output after the edit**

```text
0 false
```

**Answer** Only the second position changes. For an absent key, the first result is the element type’s zero value, which is `0` for `int`. These are single-key lookups, so they say nothing about iteration order or sorting.

## 2. Copying a map value preserves access to its data

The [shared map entries program](../lessons/047-map-sharing/main.go) uses indexing both to read an entry and to write one. In `b["x"] = 9`, the destination is the entry selected through `b`, not the variable `b`.

```go
	a := map[string]int{"x": 2}
	b := a
	b["x"] = 9
	fmt.Println(a["x"], b["x"])
```

**Question** After the write through `b`, what will the lookup through `a` report? Will the two printed numbers differ?

```sh
go run ./lessons/047-map-sharing/main.go
```

**Original output**

```text
9 9
```

**Answer** Both lookups reach the same entry. Follow the three steps:

1. The literal initializes map data with `"x"` set to `2`.
2. `b := a` copies the map value, which still refers to that data.
3. The indexed assignment changes the entry both values reach.

**Try it.** Give `b` its own literal with the same starting entry.

**Original line**

```go
	b := a
```

**Replacement line**

```go
	b := map[string]int{"x": 2}
```

**Question** Now that both maps start with `"x": 2`, what does each lookup see after the write?

**Output after the edit**

```text
2 9
```

**Answer** The second literal creates independent map data. Equal starting entries do not make the data shared. Assignment is not a deep copy, and sharing a map supplies no synchronization guarantee; both runs use a single goroutine and require no assumptions about the map’s internal layout.

## 3. Nil is a readable map state, not insertion storage

The [nil-map lookup](../lessons/048-nil-map-read/main.go) declares `m` without an initializer. The zero value of a map is `nil`, which is distinct from an initialized map with no entries.

```go
	var m map[string]int
	value, ok := m["x"]
	fmt.Println(value, ok)
```

**Question** Does this lookup reach the print, and if so, what pair does it supply?

```sh
go run ./lessons/048-nil-map-read/main.go
```

**Original output**

```text
0 false
```

**Answer** A lookup in a nil map is defined. No key is present, so the lookup supplies the zero integer and `false`.

**Try it.** Change the declaration, leaving the lookup alone.

**Original line**

```go
	var m map[string]int
```

**Replacement line**

```go
	m := map[string]int{"x": 0}
```

**Question** Which part of the printed pair distinguishes this map from the nil map for the key `"x"`?

**Output after the edit**

```text
0 true
```

**Answer** The boolean now reports a present key. The integer is still `0`, this time because that is the stored value.

Now read the [map insertion program](../lessons/049-nil-map-write/main.go). The empty literal `map[string]int{}` initializes a map but gives it no entries. The next statement uses the index as an assignment destination.

```go
	m := map[string]int{}
	m["x"] = 2
	fmt.Println(m["x"])
```

**Question** Does `"x"` have to exist before the assignment? What will the command do here?

```sh
go run ./lessons/049-nil-map-write/main.go
```

**Original output**

```text
2
```

**Answer** No entry is needed beforehand. The assignment inserts `"x"` with value `2`, and the print reads it back.

**Try it.** Replace the empty literal with a declaration that uses the map type’s zero value.

**Original line**

```go
	m := map[string]int{}
```

**Replacement line**

```go
	var m map[string]int
```

**Question** With the same map type but a different starting value, does the program fail to compile, fail during execution, or print a value?

**Panic headline after the edit**

```text
panic: assignment to entry in nil map
```

**Answer** The changed program compiles, but the indexed assignment panics before the print. Reading a nil map reports absence; inserting an entry requires an initialized map. A compiler error would not demonstrate this runtime boundary.

## 4. Struct copying follows the values of its fields

In the [copying a struct field program](../lessons/050-struct-field-copy/main.go), `struct{ N int }` is an unnamed struct type with one integer field, `N`. The literal’s `{N: 2}` supplies its starting value. The dot in `b.N` selects the field of `b`.

```go
	a := struct{ N int }{N: 2}
	b := a
	b.N = 9
	fmt.Println(a.N, b.N)
```

**Question** What does the print read from each struct after the assignment to `b.N`?

```sh
go run ./lessons/050-struct-field-copy/main.go
```

**Original output**

```text
2 9
```

**Answer** The struct copy copies the integer field value into `b`. The later write changes only `b`’s field.

**Try it.** Change the destination of the write, leaving the struct copy and the print in place.

**Original line**

```go
	b.N = 9
```

**Replacement line**

```go
	a.N = 9
```

**Question** Since `b` was initialized before the write to `a.N`, what will the two field reads show now?

**Output after the edit**

```text
9 2
```

**Answer** The selector now names the field of `a`. The field of `b` still holds the integer it got when the copy was made.

Compare [a slice field in a copied struct](../lessons/051-struct-reference-field/main.go). Here `Values` is a slice of integers, initially with one element. `b.Values[0]` selects the slice field and then indexes through it; the assignment does not replace the slice field itself.

```go
	a := struct{ Values []int }{Values: []int{2}}
	b := a
	b.Values[0] = 9
	fmt.Println(a.Values[0], b.Values[0])
```

**Question** How many backing elements are read by the final print, and what numbers will it show?

```sh
go run ./lessons/051-struct-reference-field/main.go
```

**Original output**

```text
9 9
```

**Answer** Both reads reach the same backing element. Each struct has its own slice field, but the copied descriptor still refers to the original backing array. The integer-field example and this one follow the same copying rule: the field value is copied, not everything reachable from it.

**Try it.** Change just the value written to the element.

**Original line**

```go
	b.Values[0] = 9
```

**Replacement line**

```go
	b.Values[0] = 8
```

**Question** Which of the two reads will pick up the new value?

**Output after the edit**

```text
8 8
```

**Answer** Both reads pick it up. Changing the number changes neither descriptor nor which element it reaches. This shows sharing, not how to make a deep clone.

## 5. A copied pointer still identifies the same variable

In [copying a pointer](../lessons/052-pointer-copy/main.go), `&n` takes the address of `n`, producing a value of type `*int` (pointer to `int`). In an expression like `*q`, the star instead means to access the variable that `q` points to. This is called dereferencing. See the spec’s [Address operators](https://go.dev/ref/spec#Address_operators).

```go
	n := 2
	p := &n
	q := p
	*q = 9
	fmt.Println(n, *p)
```

**Question** Does `q := p` give you a second integer variable or another way to reach the first one? What will the print show?

```sh
go run ./lessons/052-pointer-copy/main.go
```

**Original output**

```text
9 9
```

**Answer** Only the pointer is copied. It still identifies `n`, so `*q = 9` writes to `n`. The print reads that variable once by name and once through `p`.

**Try it.** Write a different integer through `q`.

**Original line**

```go
	*q = 9
```

**Replacement line**

```go
	*q = 8
```

**Question** What will the direct read of `n` and the indirect read through `p` each report now?

**Output after the edit**

```text
8 8
```

**Answer** Both report `8`. Nothing changed about the pointer values; the assignment changed the integer they reach.

The [nil pointer program](../lessons/053-nil-pointer/main.go) uses the same pointer operations, but its print reads only `n`. A pointer’s zero value is `nil`, meaning it points to no variable. First trace the original code, which uses an address rather than a zero value.

```go
	n := 2
	p := &n
	q := p
	*q = 9
	fmt.Println(n)
```

**Question** What value will the direct read of `n` see after the assignment through `q`?

```sh
go run ./lessons/053-nil-pointer/main.go
```

**Original output**

```text
9
```

**Answer** `q` holds a copy of the address of `n`, so the write reaches `n` before the print reads it.

**Try it.** Insert `q = nil` between the pointer copy and the write through `q`.

**Original region**

```go
	q := p
	*q = 9
```

**Replacement region**

```go
	q := p
	q = nil
	*q = 9
```

**Question** Which variable, if any, can the write through `q` reach now? Does the print execute?

**Panic headline after the edit**

```text
panic: runtime error: invalid memory address or nil pointer dereference
```

**Answer** Replacing `q` does not replace `p`, which still points to `n`. But the write uses `q`, and a nil pointer has no target. The program panics at `*q = 9`, before printing. These examples establish which variable a pointer reaches, not where it is allocated or how long that allocation lasts.

## 6. Parameters copy values too

A function parameter is a local variable initialized from the argument value. In the next three programs, `main` calls `change` and prints only after the function returns. To predict what the caller sees, distinguish assigning to the parameter itself from assigning to something the parameter can reach.

### Slice: element write versus parameter replacement

In [the slice parameter program](../lessons/054-slice-parameter/main.go), `s []int` declares a slice parameter. The call `change(a)` supplies the value of `a`, and `s[0]` selects the first element through the resulting local slice value.

```go
func change(s []int) {
	s[0] = 9
}

func main() {
	a := []int{2}
	change(a)
	fmt.Println(a[0])
}
```

**Question** What will `a[0]` be when `change` returns? Trace which element the assignment reaches.

```sh
go run ./lessons/054-slice-parameter/main.go
```

**Original output**

```text
9
```

**Answer** `a` and `s` hold separate descriptors that reach the same backing element. Writing `s[0]` changes what the caller reads through `a[0]`.

**Try it.** Assign a slice literal to `s` instead of assigning an integer to `s[0]`.

**Original line**

```go
	s[0] = 9
```

**Replacement line**

```go
	s = []int{9}
```

**Question** After this call, which slice will `a[0]` index, and what value will it find?

**Output after the edit**

```text
2
```

**Answer** The assignment stores a new descriptor only in `s`. The caller’s `a` still reaches the original backing element, which was not written to.

### Pointer: target write versus parameter replacement

In [the pointer parameter program](../lessons/055-pointer-parameter/main.go), `p *int` declares a pointer parameter. The argument `&n` is a pointer value, while the final print reads the integer `n` directly.

```go
func change(p *int) {
	*p = 9
}

func main() {
	n := 2
	change(&n)
	fmt.Println(n)
}
```

**Question** Does the write in `change` reach the integer in `main`? What will `main` print?

```sh
go run ./lessons/055-pointer-parameter/main.go
```

**Original output**

```text
9
```

**Answer** The copy sent to `p` still points to `n`. The assignment writes through that pointer, so passing the pointer by value does not prevent mutation of its target.

**Try it.** Replace the body of `change` with two statements. The semicolon separates them on the same line: declare `other`, then assign its address to `p`.

**Original region**

```go
	*p = 9
```

**Replacement region**

```go
	other := 9; p = &other
```

**Question** The function still uses `9`, but where is that integer stored now? What number does `main` read?

**Output after the edit**

```text
2
```

**Answer** The integer `9` initializes `other`. The assignment changes only the local pointer `p`; it never writes through the old pointer to `n`. Passing `&n` does not make the parameter another name for the caller’s variable.

### Map: entry write versus parameter replacement

In [the map parameter program](../lessons/056-map-parameter/main.go), `m map[string]int` declares a map parameter. Compare `m["x"]`, which selects an entry, with `m`, which names the parameter variable itself.

```go
func change(m map[string]int) {
	m["x"] = 9
}
```

The caller supplies the map and reads its entry after the call.

```go
func main() {
	a := map[string]int{"x": 2}
	change(a)
	fmt.Println(a["x"])
}
```

**Question** What entry does the indexed assignment in `change` reach, and what will `a["x"]` read after the call?

```sh
go run ./lessons/056-map-parameter/main.go
```

**Original output**

```text
9
```

**Answer** The map value copied into `m` reaches the same map data as `a`. The indexed write changes the existing `"x"` entry in that data.

**Try it.** Put the new entry in a map literal and assign that map to `m`.

**Original line**

```go
	m["x"] = 9
```

**Replacement line**

```go
	m = map[string]int{"x": 9}
```

**Question** After `change` returns, which map supplies the printed entry, and what is its value?

**Output after the edit**

```text
2
```

**Answer** The assignment stores a fresh map value only in `m`. The caller reads the original entry. As with the slice and pointer examples, the call copies a value; it does not let the function replace the caller’s variable by assigning to the parameter.

## Comprehension checks

**Question 1** Does a lookup result of zero establish absence?

**Answer 1** No. In [map presence](../lessons/046-map-presence/main.go), a stored zero gives `0 true` and a missing key gives `0 false`. The second result distinguishes the cases.

**Question 2** Why does a nil-map insertion fail even though a nil-map lookup succeeds?

**Answer 2** Go defines [reading a nil map](../lessons/048-nil-map-read/main.go) to report absence. [Writing to a nil map](../lessons/049-nil-map-write/main.go) requires initialized map data. The write compiles but panics when executed; it is not a type rejection.

**Question 3** Why does the copied struct with a slice field still share an element?

**Answer 3** Copying [a slice field in a copied struct](../lessons/051-struct-reference-field/main.go) copies the descriptor, not the backing array. Each struct’s field still reaches the same element.

**Question 4** Why do all three parameter-replacement variants leave the caller’s printed value at `2`?

**Answer 4** Each replaces a local parameter value. [The slice parameter](../lessons/054-slice-parameter/main.go) stops using the original descriptor without writing the old element; [the pointer parameter](../lessons/055-pointer-parameter/main.go) gets a different address without writing the old target; [the map parameter](../lessons/056-map-parameter/main.go) gets a new map without writing the old entry.

Carry these two questions into the next chapter: which variable receives the assignment, and what does its value let you reach? Defined types, methods, and interfaces add rules about type identity and available operations without changing these copying rules.
