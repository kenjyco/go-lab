# Chapter 07 — Maps, structs, pointers, and parameters

[Course index](README.md) · Previous: [Arrays, slices, and backing storage](06-arrays-slices-and-backing-storage.md)

## Prerequisites and the central question

You should be comfortable with zero values, assignment, multiple results, and function parameters. From the previous chapter, retain the distinction between a copied slice descriptor and the backing elements it references. If that distinction is uncertain, revisit it before continuing.

Goals 046–056 extend one question: **what value was copied, and what storage can that value still reach?** Maps share entry data after assignment; structs copy their fields; pointers identify variables; parameters receive values. These are compatible rules, not competing explanations of assignment. By the end, you should be able to distinguish changing a local binding from changing something reached through its value.

## Replay discipline

All commands start at the repository root and require installed **Go 1.27 or newer**. `GOTOOLCHAIN=local` selects the installed toolchain. The prefix syntax below is POSIX shell syntax; on another shell, set that environment variable using its native syntax.

Predict each result before running. Every controlled variant below is a **disposable hypothetical edit**: make only the specified change in a disposable copy, repeat the same command there, and then rerun the unchanged baseline. Do not change your baseline. Compare stdout, stderr, and exit status directly; do not mask a failure with a pipeline or a later command.

These programs are finite and nonblocking, so no external timeout is needed. All successful results below have exit status 0, empty stderr, and a trailing newline on stdout. There are no test selectors here: the lessons observe printed values directly. The two failing variants are runtime panics, not compile failures, vet rejections, assertion failures, blocking, or race-detector reports. Full panic traces contain platform- and path-dependent details and are not portable expected strings.

## 1. A value alone cannot establish map presence

Read [Goal 046](../goals/046-map-presence.md) and its [source](../lessons/046-map-presence/main.go). A map associates keys with element values. Here the keys are comparable strings and the elements are integers. Extract:

```go
	m := map[string]int{"x": 0}
	// Spec: Index expressions return the element zero value for a missing key.
	// The second result distinguishes a stored zero from an absent entry.
	value, ok := m["x"]
	fmt.Println(value, ok)
```

**Predict:** does retrieving zero mean the key was absent?

```sh
GOTOOLCHAIN=local go run ./lessons/046-map-presence/main.go
```

Expected stdout is `0 true`. The map contains `"x"`, and its stored value happens to be zero. **Disposable hypothetical edit:** change only the lookup key from `"x"` to `"y"`. The result becomes `0 false`.

The lookup has two independent pieces of information. The first position is the stored value, or the element type's zero value if absent. The second position reports presence. Without it, these two states collapse to the same integer result. Nothing here establishes map iteration order or sorting: this program performs a lookup, not an iteration.

## 2. Copying a map value preserves access to its data

[Goal 047](../goals/047-map-sharing.md) and its [source](../lessons/047-map-sharing/main.go) separate two map variables from their entry data. Extract:

```go
	a := map[string]int{"x": 2}
	b := a
	b["x"] = 9
	fmt.Println(a["x"], b["x"])
```

**Predict:** will this resemble copying an integer, or copying a slice descriptor?

```sh
GOTOOLCHAIN=local go run ./lessons/047-map-sharing/main.go
```

Expected stdout is `9 9`. Trace it in three steps:

1. The literal initializes map data containing `"x"` with value 2.
2. `b := a` copies a map value whose reference still reaches that data.
3. `b["x"] = 9` changes the shared entry, not the map variable `b` itself.

**Disposable hypothetical edit:** replace only `b := a` with `b := map[string]int{"x": 2}`. The output becomes `2 9`. This second literal initializes independent data; equal starting entries do not imply shared identity.

The reference model explains observable sharing without requiring a particular internal map layout. Assignment is not a deep-copy operation, and sharing supplies no synchronization guarantee. These single-goroutine observations make no concurrency claim.

## 3. Nil is a readable map state, not insertion storage

Now distinguish absence of a key from absence of initialized map storage. Read [Goal 048](../goals/048-nil-map-read.md) and its [source](../lessons/048-nil-map-read/main.go). The declaration `var m map[string]int` gives the nil zero value.

**Predict:** does looking up `"x"` panic, or report absence?

```sh
GOTOOLCHAIN=local go run ./lessons/048-nil-map-read/main.go
```

It prints `0 false`. Reading a nil map is defined: no entry is present, so the result is the integer zero value and false. **Disposable hypothetical edit:** change only that declaration to `m := map[string]int{"x": 0}`. The output becomes `0 true`.

[Goal 049](../goals/049-nil-map-write.md) and its [source](../lessons/049-nil-map-write/main.go) test the other side of the boundary. The baseline initializes `m := map[string]int{}`, then assigns `m["x"] = 2` and prints the entry.

**Predict:** does an initialized map need an existing entry before this assignment?

```sh
GOTOOLCHAIN=local go run ./lessons/049-nil-map-write/main.go
```

It prints `2`. **Disposable hypothetical edit:** change only that initialization to `var m map[string]int`. The same insertion now panics at runtime; stdout is empty and the command exits nonzero. The failure is assignment to an entry in a nil map, before the print executes.

The changed program is type-correct: both declarations give `m` the same map type. The runtime state differs. Do not treat every nonzero exit as confirmation; a syntax error would not establish this boundary. Conversely, Goal 048's successful read does not promise that every operation on nil succeeds.

## 4. Struct copying follows the values of its fields

[Goal 050](../goals/050-struct-field-copy.md) and its [source](../lessons/050-struct-field-copy/main.go) use an anonymous struct type so no defined-type rules are needed. `struct{ N int }` describes one integer field; the literal gives `N` the value 2. After `b := a`, the two struct variables contain separate integer field values.

**Predict:** what happens after `b.N = 9`?

```sh
GOTOOLCHAIN=local go run ./lessons/050-struct-field-copy/main.go
```

Output is `2 9`. **Disposable hypothetical edit:** change only the write target from `b.N` to `a.N`. Output becomes `9 2`. The selector identifies which struct's field storage receives the assignment.

But “structs are copied” does not imply that everything reachable from their fields becomes independent. Compare [Goal 051](../goals/051-struct-reference-field.md) and its [source](../lessons/051-struct-reference-field/main.go). Extract:

```go
	a := struct{ Values []int }{Values: []int{2}}
	b := a
	b.Values[0] = 9
	fmt.Println(a.Values[0], b.Values[0])
```

**Predict:** does the struct boundary remove slice sharing?

```sh
GOTOOLCHAIN=local go run ./lessons/051-struct-reference-field/main.go
```

Output is `9 9`. The struct copy includes a copied slice descriptor. Each struct has its own field value, but both descriptors still reach the same backing element. `b.Values[0]` first selects `b`'s slice field, then follows that slice to the shared element. It does not replace the field.

**Disposable hypothetical edit:** change only the assigned element value from 9 to 8. Output becomes `8 8`. This confirms the shared element; it does not implement or test a deep clone. The integer-field and slice-field results follow the same field-copy rule. Their field values have different relationships to other storage.

## 5. A copied pointer still identifies the same variable

Read [Goal 052](../goals/052-pointer-copy.md) and its [source](../lessons/052-pointer-copy/main.go). Extract:

```go
	n := 2
	// Address operator &: p has type *int and points to n.
	p := &n
	// Pointer assignment copies the target address, not the integer.
	q := p
	// Dereference operator * accesses n through either pointer.
	*q = 9
	fmt.Println(n, *p)
```

`&n` obtains a pointer to `n`. In the type `*int`, the star means “pointer to int”; in the expression `*q`, it means access the pointed-to variable.

**Predict:** how many integer variables does this trace need?

```sh
GOTOOLCHAIN=local go run ./lessons/052-pointer-copy/main.go
```

Output is `9 9`. Both pointer values designate `n`; assigning through `*q` changes that variable. Reading `n` directly or through `*p` therefore observes 9. **Disposable hypothetical edit:** change only `*q = 9` to `*q = 8`. Output becomes `8 8`.

A pointer need not designate a variable. [Goal 053](../goals/053-nil-pointer.md) and its [source](../lessons/053-nil-pointer/main.go) repeat the pointer-copy trace but print only `n`.

**Predict the baseline before introducing nil:**

```sh
GOTOOLCHAIN=local go run ./lessons/053-nil-pointer/main.go
```

It prints `9`. **Disposable hypothetical edit:** insert only `q = nil` immediately before `*q = 9`. The command now panics on nil-pointer dereference, exits nonzero, and prints no value line. Nil is the zero pointer value and designates no variable. Rebinding `q` does not also rebind `p`; the failure is specifically using `q` to reach a target it no longer has.

These traces require neither printed addresses nor claims about stack versus heap placement, allocation lifetime, or address arithmetic.

## 6. Parameters copy values too

The preceding assignments prepare a single explanation for three function examples. A parameter has its own storage and receives the argument value. A copied value can nevertheless provide access to shared storage.

### Slice: element write versus parameter replacement

Read [Goal 054](../goals/054-slice-parameter.md) and its [source](../lessons/054-slice-parameter/main.go). The caller creates `a := []int{2}`, calls `change(a)`, then prints `a[0]`. The function's statement is `s[0] = 9`.

**Predict:** does copying the descriptor prevent element mutation?

```sh
GOTOOLCHAIN=local go run ./lessons/054-slice-parameter/main.go
```

It prints `9`. At entry, `a` and `s` hold separate descriptors referring to the same element. The indexed assignment reaches that element. **Disposable hypothetical edit:** replace only `s[0] = 9` with `s = []int{9}`. Output becomes `2`: the new descriptor is stored only in `s`, leaving the caller's descriptor and original element unchanged.

### Pointer: target write versus parameter replacement

Read [Goal 055](../goals/055-pointer-parameter.md) and its [source](../lessons/055-pointer-parameter/main.go). The caller sets `n := 2`, passes `&n`, then prints `n`. The function assigns `*p = 9`.

**Predict:** is passing a pointer an exception to value passing?

```sh
GOTOOLCHAIN=local go run ./lessons/055-pointer-parameter/main.go
```

It prints `9`. The copied pointer still identifies `n`. **Disposable hypothetical edit:** replace only the function body with `other := 9; p = &other`. Output becomes `2`. That assigns a different pointer to local parameter storage. It neither replaces `n` nor writes through the old pointer. A pointer argument enables target mutation; it does not turn the parameter into the caller's binding.

### Map: entry write versus parameter replacement

Read [Goal 056](../goals/056-map-parameter.md) and its [source](../lessons/056-map-parameter/main.go). The caller initializes `a := map[string]int{"x": 2}`, calls `change(a)`, then prints `a["x"]`. Extract:

```go
func change(m map[string]int) {
	m["x"] = 9
}
```

**Predict using the same rule, not a special map calling convention:**

```sh
GOTOOLCHAIN=local go run ./lessons/056-map-parameter/main.go
```

It prints `9`. **Disposable hypothetical edit:** replace only the statement with `m = map[string]int{"x": 9}`. Output becomes `2`. The baseline changes shared entry data; the variant replaces only the local map value. Calling this “maps passed by reference” obscures exactly the distinction the controlled change exposes. Maps, pointers, and slices all use value passing.

## Comprehension checks

1. **Does a lookup result of zero establish absence?** No. Goal 046's stored zero yields `0 true`; its missing key yields `0 false`. Presence requires the second result. See [source](../lessons/046-map-presence/main.go) and [goal](../goals/046-map-presence.md).
2. **Why does a nil-map insertion fail even though a nil-map lookup succeeds?** The language defines reads to report absence, but insertion requires initialized map storage. The insertion program compiles and then panics; it is not a type rejection. See [048 source](../lessons/048-nil-map-read/main.go)/[goal](../goals/048-nil-map-read.md) and [049 source](../lessons/049-nil-map-write/main.go)/[goal](../goals/049-nil-map-write.md).
3. **Why does the copied struct in Goal 051 still share an element?** Its copied field is a slice descriptor, not a new backing array. Both field values reach the same element. See [source](../lessons/051-struct-reference-field/main.go) and [goal](../goals/051-struct-reference-field.md).
4. **Why do all three parameter-rebinding variants leave the caller's printed value at 2?** Each replaces only local parameter storage. None writes the old shared element, pointed-to variable, or map entry. See [054 source](../lessons/054-slice-parameter/main.go)/[goal](../goals/054-slice-parameter.md), [055 source](../lessons/055-pointer-parameter/main.go)/[goal](../goals/055-pointer-parameter.md), and [056 source](../lessons/056-map-parameter/main.go)/[goal](../goals/056-map-parameter.md).

Carry forward two separate questions: **which binding receives this assignment, and what target does its value reach?** Next, defined types, methods, and interfaces will add type identity and method availability to this storage model—not replace the copying rules.
