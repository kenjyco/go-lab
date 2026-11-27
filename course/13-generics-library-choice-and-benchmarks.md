# Chapter 13 — Generics, library choice, and benchmarks

[Course index](README.md) · Previous: [Testing, vet, and executable evidence](12-testing-vet-and-executable-evidence.md) · Next: [Channels, goroutines, and joins](14-channels-goroutines-and-joins.md)

## Prerequisites: establish behavior before generalizing

**How can we share one search across types without changing what it promises, and what evidence would justify using it instead of the standard library?** Chapter 12 separated assertions that actually ran from checks that stopped a test before it ran. Here we'll use that distinction to test a contract, read a generic signature, and measure a workload only after checking correctness.

You need functions and early returns, slices and zero-based indexing, `for` and `range`, defined types versus aliases, and Chapter 12's table tests. You don't need to know generics or benchmarks yet. The first five packages have empty `main` functions; their tests, not their applications, are how we observe the search. The last example is a library package named `search`.

Use **Go 1.27 or newer** from the repository root, the directory containing `go.mod`. Run the commands in a POSIX shell or PowerShell for the single-quoted selectors; with Windows `cmd.exe`, use double quotes instead (see the [course shell instructions](../OPERATORS-GUIDE.md#run-tests-that-actually-check-behavior)). Make edits only in a [disposable practice copy](README.md#create-a-disposable-practice-checkout), repeat the same commands from its root with the same selectors and limits, and restore the baseline between alternatives.

The historical observations below were recorded with Go 1.27.3 on darwin/arm64 with an Apple M3 Pro.

## 1. The contract includes *earliest*

A **contract** describes what callers can rely on. This `Index` reads a slice without changing its elements and returns the earliest matching index, or `-1` when there is no match. Because indices start at zero, `-1` can't be confused with the position of an element.

[083-first-match-search/main.go](../lessons/083-first-match-search/main.go)

```go
// Index returns the earliest matching index, or -1 if target is absent.
// It reads the slice without changing its elements.
func Index(values []int, target int) int {
	for i := 0; i < len(values); i++ {
		// No element before i matched; returning here preserves the first match.
		if values[i] == target {
			return i
		}
	}
	// Exhaustion, including an empty slice, means there was no match.
	return -1
}
```

Follow the loop from left to right. Its **invariant** is a fact that holds before each comparison: no element at a smaller index matched. At index 0 there are no earlier elements. A failed comparison lets that fact carry over to the next index; a successful comparison returns immediately, while it still identifies the first match. An empty slice skips the loop entirely.

[083-first-match-search/main_test.go](../lessons/083-first-match-search/main_test.go)

```go
func TestFirstMatch(t *testing.T) {
	probeTarget, probeWant := 4, 0
	probe := []int{4, 7, 4}
	if got := Index(probe, probeTarget); got != probeWant {
		t.Errorf("Index(%v, %d) = %d, want %d", probe, probeTarget, got, probeWant)
	}

	// These fixed boundaries remain independent of the focused probe.
	cases := []struct {
		name   string
		values []int
		target int
		want   int
	}{
		{name: "empty", values: []int{}, target: 4, want: -1},
		{name: "absent", values: []int{4, 7, 4}, target: 8, want: -1},
		{name: "duplicate", values: []int{7, 4, 4}, target: 4, want: 1},
	}
	for _, tc := range cases {
		if got := Index(tc.values, tc.target); got != tc.want {
			t.Errorf("%s: Index(%v, %d) = %d, want %d", tc.name, tc.values, tc.target, got, tc.want)
		}
	}
}
```

The focused probe searches `[4, 7, 4]` for `4`. The fixed rows separately cover an empty slice, an absent target, and duplicates whose first match is not at index zero. Each assertion compares the returned index with a fixed expected value; `Errorf` marks a mismatch without stopping the remaining checks. In the command, `-v` shows the test name, `-count=1` requests a fresh run, and `^` and `$` anchor the `-run` selector to the whole name. See [`go test` flags](https://pkg.go.dev/cmd/go#hdr-Testing_flags).

**Predict:** Which occurrence does the probe return, and does its loop even look at the other `4`? Which fixed rows reach the final return?

```sh
go test -v -count=1 -timeout=10s -run '^TestFirstMatch$' ./lessons/083-first-match-search
```

The run exited 0. The verbose harness reported `=== RUN   TestFirstMatch` and `--- PASS: TestFirstMatch`. The probe stops at index 0; the empty and absent rows reach `-1`, while the fixed duplicate row stops at index 1. The test checks indices, not whether the input remained unchanged; for that part of the contract, notice the implementation never assigns to an element.

Try a different query on the same probe slice. Change the target and its paired expectation together, leaving the fixed rows alone.

In [083-first-match-search/main_test.go](../lessons/083-first-match-search/main_test.go)

**Original region**

```go
	probeTarget, probeWant := 4, 0
```

**Replacement region**

```go
	probeTarget, probeWant := 8, -1
```

**Predict:** How many elements must the edited probe examine, and will the same test still pass?

The edited run exited 0 with `--- PASS: TestFirstMatch` again. All three comparisons fail, so the result is `-1`. This changes the probe, not the search or its contract.

## 2. Generalize the operation, not its meaning

Integer and string searches can use the same loop because both need equality, not arithmetic or ordering. In a generic declaration, square brackets after the function name declare **type parameters**. In `[T comparable]`, `T` stands for a type, and `comparable` is a **constraint** that allows the body to use `==` on values of that type. The parentheses still declare ordinary parameters: `values` is a slice of `T`, `target` is a `T`, and the result is still an `int`. See the Go spec's [Type parameter declarations](https://go.dev/ref/spec#Type_parameter_declarations).

[084-generic-search/main.go](../lessons/084-generic-search/main.go)

```go
// Index returns the first matching index, or -1 if no element matches.
// T is a type parameter; comparable permits == on elements of that type.
// Equality is the shared operation, so int and string need no separate searches.
func Index[T comparable](values []T, target T) int {
	for i, value := range values {
		// No earlier element matched; returning here preserves the first match.
		if value == target {
			return i
		}
	}
	return -1
}
```

The calls needn't spell out `Index[int]` or `Index[string]`. [Type inference](https://go.dev/ref/spec#Type_inference) uses the arguments to determine `T`: the `[]int` call searches integers, and the `[]string` call searches strings. The elements aren't converted to interface values to make the loop generic. Here `range` supplies both the index and the element; the early return still makes the same first-match promise.

[084-generic-search/main_test.go](../lessons/084-generic-search/main_test.go)

```go
func TestGenericIndex(t *testing.T) {
	// Calls infer T from concrete arguments: int here, string below.
	if got := Index([]int{4, 7, 4}, 4); got != 0 {
		t.Errorf("integer probe: got %d, want 0", got)
	}
	probeTarget, probeWant := "a", 0
	if got := Index([]string{"a", "b", "a"}, probeTarget); got != probeWant {
		t.Errorf("string probe: got %d, want %d", got, probeWant)
	}

	// Fixed cases retain the contract independently of either probe.
	intCases := []struct {
		name   string
		values []int
		target int
		want   int
	}{
		{"empty", []int{}, 4, -1},
		{"absent", []int{4, 7, 4}, 8, -1},
		{"duplicate", []int{4, 7, 4}, 4, 0},
		{"later", []int{4, 7, 4}, 7, 1},
	}
	for _, tc := range intCases {
		if got := Index(tc.values, tc.target); got != tc.want {
			t.Errorf("int/%s: Index(%v, %d) = %d, want %d", tc.name, tc.values, tc.target, got, tc.want)
		}
	}

	stringCases := []struct {
		name   string
		values []string
		target string
		want   int
	}{
		{"empty", []string{}, "a", -1},
		{"absent", []string{"a", "b", "a"}, "z", -1},
		{"duplicate", []string{"a", "b", "a"}, "a", 0},
		{"later", []string{"a", "b", "a"}, "b", 1},
	}
	for _, tc := range stringCases {
		if got := Index(tc.values, tc.target); got != tc.want {
			t.Errorf("string/%s: Index(%v, %q) = %d, want %d", tc.name, tc.values, tc.target, got, tc.want)
		}
	}
}
```

Each type has a focused probe and fixed rows for empty, absent, duplicate, and later matches. The probe slices are `[4, 7, 4]` and `["a", "b", "a"]`, with targets `4` and `"a"` respectively.

**Predict:** Do the two probes stop at the same index? What changes in the fixed rows that search for `7` or `"b"`?

```sh
go test -v -count=1 -timeout=10s -run '^TestGenericIndex$' ./lessons/084-generic-search
```

The harness reported `=== RUN   TestGenericIndex` and `--- PASS: TestGenericIndex`; the command exited 0. Both probes stop at index 0, while the later-match rows skip it and stop at index 1. The assertions check each result against its own expectation, not merely against the result for the other type.

Now change just the string probe's query and paired expectation in the practice copy.

In [084-generic-search/main_test.go](../lessons/084-generic-search/main_test.go)

**Original region**

```go
	probeTarget, probeWant := "a", 0
```

**Replacement region**

```go
	probeTarget, probeWant := "z", -1
```

**Predict:** Does the string probe still return early? Does changing it affect the type inferred for the integer call?

The rerun exited 0 with `--- PASS: TestGenericIndex`. The string probe exhausts the slice and returns `-1`; the integer call still infers `int` from its own arguments. Neither fixed table changed.

## 3. A constraint grants permission inside the body

The compiler checks a generic body against its declared constraint, not just against the calls in today's tests. A constraint describes a **type set**: the types it admits. The predeclared `any` is an alias for the empty interface and doesn't restrict that set to types supporting equality. For example, it admits slice types, and Go doesn't let you compare two slices with `==`. The search compares *elements*, so a slice of integers is fine even though the slice itself isn't comparable. See the Go spec's [Type constraints](https://go.dev/ref/spec#Type_constraints) and [Comparison operators](https://go.dev/ref/spec#Comparison_operators).

[085-constraint-permission/main.go](../lessons/085-constraint-permission/main.go)

```go
// Index returns the first matching index, or -1 if target is absent.
// The comparable constraint permits equality in the generic body.
// An interface holding a non-comparable dynamic value can still panic during
// comparison: comparable is not a universal runtime no-panic guarantee.
func Index[T comparable](values []T, target T) int {
	for i, value := range values {
		if value == target {
			return i
		}
	}
	return -1
}
```

[085-constraint-permission/main_test.go](../lessons/085-constraint-permission/main_test.go)

```go
func TestConstraint(t *testing.T) {
	integers := []struct {
		name   string
		values []int
		target int
		want   int
	}{
		{"duplicate first match", []int{4, 7, 4}, 4, 0},
		{"later match", []int{4, 7, 4}, 7, 1},
		{"absent", []int{4, 7, 4}, 9, -1},
		{"empty", []int{}, 4, -1},
		{"nil", nil, 4, -1},
	}
	for _, tc := range integers {
		if got := Index(tc.values, tc.target); got != tc.want {
			t.Errorf("integer %s: Index(%v, %d) = %d, want %d", tc.name, tc.values, tc.target, got, tc.want)
		}
	}

	strings := []struct {
		name   string
		values []string
		target string
		want   int
	}{
		{"duplicate first match", []string{"a", "b", "a"}, "a", 0},
		{"later match", []string{"a", "b", "a"}, "b", 1},
		{"absent", []string{"a", "b", "a"}, "z", -1},
		{"empty", []string{}, "a", -1},
		{"nil", nil, "a", -1},
	}
	for _, tc := range strings {
		if got := Index(tc.values, tc.target); got != tc.want {
			t.Errorf("string %s: Index(%v, %q) = %d, want %d", tc.name, tc.values, tc.target, got, tc.want)
		}
	}
}
```

Both tables check a duplicate, a later match, and a missing target. They also distinguish a nil slice (no underlying array) from a non-nil empty slice. Both have length zero and give `range` nothing to visit. Only the expected index is asserted for each row.

**Predict:** With `T comparable`, can the compiler accept the equality expression? What should the nil and empty cases return for both types?

```sh
go test -v -count=1 -timeout=10s -run '^TestConstraint$' ./lessons/085-constraint-permission
```

The harness reported `=== RUN   TestConstraint` and `--- PASS: TestConstraint`; the command exited 0. With `int` and `string` admitted by the constraint, the selected test could run, and every nil or empty input reached `return -1` without comparing any elements.

Try loosening the constraint while keeping the same body and callers.

In [085-constraint-permission/main.go](../lessons/085-constraint-permission/main.go)

**Original region**

```go
func Index[T comparable](values []T, target T) int {
```

**Replacement region**

```go
func Index[T any](values []T, target T) int {
```

**Predict:** Does the compiler accept the equality because the tests call `Index` only with integers and strings? Will there be a `TestConstraint` run marker?

The edited command exited 1 with `[build failed]` and no `=== RUN   TestConstraint`. The compiler diagnostic, without its location, was:

```text
invalid operation: value == target (incomparable types in type set)
```

The body lost permission to compare two values of `T`. This isn't a default vet precheck, a failed assertion, or a panic: compilation stopped the test from running.

There's a separate runtime caveat. Under Go's [constraint satisfaction rules](https://go.dev/ref/spec#Satisfying_a_type_constraint), an interface type argument can satisfy `comparable`. If two interface values being compared both hold the same non-comparable concrete type, such as `[]int`, the comparison can panic. The concrete types held in interface values are their **dynamic types**. The integer and string tests don't exercise that boundary.

## 4. Compare with a contract, not just another implementation

The standard library already supplies [`slices.Index`](https://pkg.go.dev/slices#Index), which documents the first occurrence or `-1`. This lesson searches values of `Numbers`, a defined type with underlying type `[]int`. The custom function takes an unnamed `[]T`; with `T` inferred as `int`, a `Numbers` value is assignable to `[]int` because the underlying types match and one type is unnamed. No explicit conversion is needed. The library also accepts `Numbers`; we'll unpack its signature next. See the Go spec's [Assignability](https://go.dev/ref/spec#Assignability).

[086-library-search/main.go](../lessons/086-library-search/main.go)

```go
// Numbers is a defined slice type, not an alias; both searches accept it.
type Numbers []int

// Index returns the first equal element's index, or -1 if none matches.
// comparable permits ==; interface values with non-comparable dynamic values
// can still panic during comparison.
func Index[T comparable](s []T, target T) int {
	for i, v := range s {
		if v == target {
			return i
		}
	}
	return -1
}
```

[086-library-search/main_test.go](../lessons/086-library-search/main_test.go)

```go
import (
	"slices"
	"testing"
)

func TestIndexAgreement(t *testing.T) {
	// slices.Index specifies the first match, or -1 when absent.
	// Fixed expectations check that contract as well as agreement.
	cases := []struct {
		name   string
		s      Numbers
		target int
		want   int
	}{
		{name: "nil", s: nil, target: 4, want: -1},
		{name: "empty", s: Numbers{}, target: 4, want: -1},
		{name: "absent", s: Numbers{4, 7, 4}, target: 8, want: -1},
		{name: "ordinary", s: Numbers{4, 7, 9}, target: 7, want: 1},
		{name: "duplicate", s: Numbers{4, 7, 4}, target: 4, want: 0},
	}
	for _, tc := range cases {
		custom := Index(tc.s, tc.target)
		library := slices.Index(tc.s, tc.target)
		if custom != tc.want || library != tc.want {
			t.Errorf("%s: input %v, target %d: custom %d, library %d; want %d", tc.name, tc.s, tc.target, custom, library, tc.want)
		}
	}
	// These cases observe agreement, not a proof for every input.
}
```

The test calls both functions for every row. The condition uses `||` (logical “or”): either result differing from `want` is enough to report an error. Comparing the functions only to each other would let two wrong answers agree. These rows are evidence about specific inputs, not an exhaustive proof.

**Predict:** For `Numbers{4, 7, 4}` with target `4`, which result must each call supply to pass the duplicate row? How should the absent row differ?

```sh
go test -v -count=1 -timeout=10s -run '^TestIndexAgreement$' ./lessons/086-library-search
```

The harness reported `=== RUN   TestIndexAgreement` and `--- PASS: TestIndexAgreement`; the command exited 0. Both functions met each fixed expectation, including index 0 in the duplicate row and `-1` in the absent row.

Now let the custom loop remember the most recent matching index instead of returning on a match. Start that remembered index at `-1` so no match still has a distinct result. Leave the library call and expectations alone.

In [086-library-search/main.go](../lessons/086-library-search/main.go)

**Original region**

```go
func Index[T comparable](s []T, target T) int {
	for i, v := range s {
		if v == target {
			return i
		}
	}
	return -1
}
```

**Replacement region**

```go
func Index[T comparable](s []T, target T) int {
	last := -1
	for i, v := range s {
		if v == target {
			last = i
		}
	}
	return last
}
```

**Predict:** Which rows distinguish remembering a match from returning immediately? For the duplicate row, what value is left in `last` at the end?

The edited command exited 1 after `=== RUN   TestIndexAgreement`, with `--- FAIL: TestIndexAgreement`. The assertion payload was:

```text
duplicate: input [4 7 4], target 4: custom 2, library 0; want 0
```

The custom loop stores 0, leaves it alone at index 1, then overwrites it with 2. All the other rows have at most one match, so they can't expose the change. This time compilation succeeded and an assertion actually ran. For ordinary first-match search, prefer `slices.Index`: the custom version adds code to maintain without providing a needed capability.

## 5. Read the two restrictions separately

The next function is a **forwarding wrapper**: it sends the same arguments to `slices.Index` and returns the library result unchanged. It gives us a small place to read the library-shaped signature. `S` names the whole slice type; `E` names its element type. The tilde in `S ~[]E` means “any type whose underlying type is `[]E`.” For `Numbers`, that underlying type is `[]int`, even though `Numbers` is a distinct type, not another spelling of `[]int`. Separately, `E comparable` requires elements to support equality. See the Go spec's [General interfaces](https://go.dev/ref/spec#General_interfaces) and [Underlying types](https://go.dev/ref/spec#Underlying_types).

[087-underlying-slice-constraint/main.go](../lessons/087-underlying-slice-constraint/main.go)

```go
import "slices"

// Numbers is a distinct defined type, not an alias for []int.
type Numbers []int

// Index is a signature probe; prefer slices.Index for ordinary searches.
// S admits slice types whose underlying type is []E, including Numbers.
// E separately permits element equality; interface elements with incomparable
// dynamic values can still panic during comparison.
func Index[S ~[]E, E comparable](s S, target E) int {
	return slices.Index(s, target)
}
```

[087-underlying-slice-constraint/main_test.go](../lessons/087-underlying-slice-constraint/main_test.go)

```go
func TestDefinedSlice(t *testing.T) {
	cases := []struct {
		name   string
		values Numbers
		target int
		want   int
	}{
		{name: "nil", values: nil, target: 4, want: -1},
		{name: "empty", values: Numbers{}, target: 4, want: -1},
		{name: "absent", values: Numbers{4, 7, 4}, target: 9, want: -1},
		{name: "ordinary", values: Numbers{4, 7, 4}, target: 7, want: 1},
		{name: "duplicate", values: Numbers{4, 7, 4}, target: 4, want: 0},
	}
	for _, tc := range cases {
		if got := Index(tc.values, tc.target); got != tc.want {
			t.Errorf("%s: Index(%v, %d) = %d, want %d", tc.name, tc.values, tc.target, got, tc.want)
		}
	}
}
```

Every row passes a `Numbers` value, including the nil and empty rows. The table checks the returned integer, not any conversion or change to the slice.

**Predict:** What types do `S` and `E` stand for when the duplicate row calls the wrapper? What index should the forwarded call return?

```sh
go test -v -count=1 -timeout=10s -run '^TestDefinedSlice$' ./lessons/087-underlying-slice-constraint
```

The harness reported `=== RUN   TestDefinedSlice` and `--- PASS: TestDefinedSlice`; the command exited 0. `S` is `Numbers`, `E` is `int`, and the library finds the first `4` at index 0. The other rows also meet their fixed expectations.

Keep the calls and element constraint the same, and remove the tilde from the slice constraint.

In [087-underlying-slice-constraint/main.go](../lessons/087-underlying-slice-constraint/main.go)

**Original region**

```go
func Index[S ~[]E, E comparable](s S, target E) int {
```

**Replacement region**

```go
func Index[S []E, E comparable](s S, target E) int {
```

**Predict:** Does `Numbers` still qualify just because its elements are integers? Will the test reach its assertions?

The edited command exited 1 with `[build failed]` and no `=== RUN   TestDefinedSlice`. The compiler reported:

```text
Numbers does not satisfy []int (possibly missing ~ for []int in []int)
```

`E` can still be `int`, but that doesn't make the distinct type `Numbers` a member of the narrowed type set for `S`. That's a constraint failure at the call, not a runtime issue. The wrapper is useful for reading the signature, not as an extra layer to add to ordinary searches.

## 6. Measure a specified workload, not “search speed”

A **benchmark** measures repeated work under specified conditions. Start with a correctness test: a fast search that breaks the duplicate case wouldn't be a good replacement. Here the `search` package keeps the generic loop and checks both it and the library against fixed expectations. `TestIndexContract` includes a duplicate row and a separate check using a defined `Numbers` slice type local to the test.

[088-benchmark-search/search.go](../lessons/088-benchmark-search/search.go)

```go
package search

// Index returns the first index equal to target, or -1 if none matches.
// Before each comparison, no earlier element has matched.
// comparable permits equality; interface values with non-comparable dynamic
// values can still panic when compared.
func Index[T comparable](values []T, target T) int {
	for i, value := range values {
		if value == target {
			return i
		}
	}
	return -1
}
```

[088-benchmark-search/search_test.go](../lessons/088-benchmark-search/search_test.go)

```go
func TestIndexContract(t *testing.T) {
	cases := []struct {
		name   string
		values []int
		target int
		want   int
	}{
		{"nil", nil, 4, -1},
		{"empty", []int{}, 4, -1},
		{"absent", []int{4, 7, 4}, 8, -1},
		{"ordinary", []int{4, 7, 9}, 7, 1},
		{"duplicate", []int{4, 7, 4}, 4, 0},
	}
	for _, tc := range cases {
		if got := Index(tc.values, tc.target); got != tc.want {
			t.Errorf("%s: Index(%v, %d) = %d, want %d", tc.name, tc.values, tc.target, got, tc.want)
		}
		if got := slices.Index(tc.values, tc.target); got != tc.want {
			t.Errorf("%s: slices.Index(%v, %d) = %d, want %d", tc.name, tc.values, tc.target, got, tc.want)
		}
	}

	type Numbers []int
	values := Numbers{4, 7, 4}
	if got := Index(values, 4); got != 0 {
		t.Errorf("Index(Numbers %v, 4) = %d, want 0", values, got)
	}
	if got := slices.Index(values, 4); got != 0 {
		t.Errorf("slices.Index(Numbers %v, 4) = %d, want 0", values, got)
	}
}
```

The benchmark uses a `*testing.B` supplied by the [`testing` benchmark harness](https://pkg.go.dev/testing#hdr-Benchmarks). [`B.Run`](https://pkg.go.dev/testing#B.Run) gives each sub-benchmark a name and calls its function. The function literal `func(b *testing.B) { ... }` can refer to the enclosing `values` and `target`, so both callbacks search the same prepared input. `make([]int, inputSize)` creates a slice of that length; the setup loop fills it with `0` through `7`. A `const` binding, such as `target`, cannot be reassigned.

[`B.Loop`](https://pkg.go.dev/testing#B.Loop) controls the repetitions and timing. Work before the first `Loop` call is excluded from its timer, and the loop form helps keep measured calls from being optimized away. Each measured iteration includes the search and its result check. `Fatalf` marks the sub-benchmark failed and stops it if the result is wrong. Thus the measurement isn't the cost of equality alone, and it doesn't include building the input slice.

[088-benchmark-search/search_test.go](../lessons/088-benchmark-search/search_test.go)

```go
// BenchmarkIndex measures absent-target integer search on identical inputs.
// Setup is shared by the two sub-benchmarks.
func BenchmarkIndex(b *testing.B) {
	const inputSize = 8
	values := make([]int, inputSize)
	for i := range values {
		values[i] = i
	}
	const target = -1

	// Setup is outside B.Loop; each measured result is checked.
	b.Run("custom", func(b *testing.B) {
		for b.Loop() {
			if got := Index(values, target); got != -1 {
				b.Fatalf("Index = %d, want -1", got)
			}
		}
	})
	b.Run("standard", func(b *testing.B) {
		for b.Loop() {
			if got := slices.Index(values, target); got != -1 {
				b.Fatalf("slices.Index = %d, want -1", got)
			}
		}
	})
}
```

Run the first command and check the named correctness test before running the second. The selector `-run '^$'` matches no ordinary test name; the second command instead selects `BenchmarkIndex` and its two sub-benchmarks. `-benchtime=200ms` requests a target duration per sample, `-count=5` repeats the measurement five times per sub-benchmark, and `-benchmem` reports bytes and allocations per operation alongside nanoseconds per operation.

**Predict:** Can `-1` match anything in the prepared slice? How many comparisons does the custom loop need per call, and does a passing benchmark alone tell you whether it handles duplicate hits correctly?

```sh
go test -v -count=1 -timeout=10s -run '^TestIndexContract$' ./lessons/088-benchmark-search
go test -run '^$' -bench '^BenchmarkIndex$' -benchmem -benchtime=200ms -count=5 -timeout=60s ./lessons/088-benchmark-search
```

The first command exited 0 with `=== RUN   TestIndexContract` and `--- PASS: TestIndexContract`. The second exited 0, printed measurements for both `BenchmarkIndex/custom-11` and `BenchmarkIndex/standard-11`, then printed `PASS`. The custom loop had to compare all eight elements; every measured call had to return `-1` or its sub-benchmark would fail. That check says nothing about which matching index a hit would return; the correctness test is the evidence for the duplicate case.

Try increasing only the benchmark's input size. The correctness test still uses its own fixed data.

In [088-benchmark-search/search_test.go](../lessons/088-benchmark-search/search_test.go)

**Original region**

```go
	const inputSize = 8
```

**Replacement region**

```go
	const inputSize = 1024
```

**Predict:** After the size change, does `-1` remain absent, and how does the custom comparison count change? Should the correctness test see a different input? Leave the timing ratio open.

Both commands again exited 0. The first showed `--- PASS: TestIndexContract`; the second printed measurements under both sub-benchmark names and reported `PASS`. With values `0` through `1023`, the custom search still checks every element and returns `-1`. That's 1024 comparisons instead of 8, or 128 times as many, not a promise of 128 times the elapsed time.

### Retained observations, not a new winner

**Predict:** When you restore the eight-element baseline, which should repeat exactly: the search result, the comparison count, or the timing samples?

The recorded baseline recheck passed both commands as well. The result and custom comparison count followed from the restored input; the timing samples varied. The table preserves every sample in recorded order. Units are ns/op, and every sample reported **0 B/op and 0 allocs/op**.

| Run and size | Custom: five samples | Standard: five samples |
| --- | --- | --- |
| Baseline, 8 | 3.815, 3.582, 3.486, 3.472, 3.479 | 3.477, 3.467, 3.512, 3.468, 3.486 |
| Disposable change, 1024 | 280.9, 261.7, 262.4, 261.9, 261.7 | 264.0, 261.5, 261.8, 262.3, 345.6 |
| Baseline recheck, 8 | 3.797, 3.711, 3.485, 3.470, 3.467 | 3.468, 3.717, 3.715, 3.716, 3.492 |

Compare your output with the named tests and sub-benchmarks first, then compare how much your samples vary. Keep the 345.6 observation rather than silently dropping it. Variation in the baseline recheck isn't evidence of a source change, and five samples don't establish a timing winner. Zero measured allocations applies to the measured work, not necessarily the setup. This workload is an absent-target search over integers; it doesn't settle performance for other hit positions, element types, machines, or toolchains.

## Comprehension checks

1. Why does replacing `comparable` with `any` stop `TestConstraint` before it can run?
2. Which kind of test input exposes the difference between first-match and last-match search, and why can't a single hit do it?
3. For `Numbers`, what does `~[]E` admit, and what separate job does `E comparable` do?
4. Why run `TestIndexContract` even if both sub-benchmarks complete successfully?

**Answer 1.** The body must be legal for the declared constraint. `any` admits types for which `value == target` is not legal, so compilation fails before any test assertion.

**Answer 2.** In `[4, 7, 4]`, target `4` has matches at indices 0 and 2, so first and last yield different answers. A single hit occupies both roles and gives the same index either way.

**Answer 3.** `~[]E` admits the defined type `Numbers` because its underlying type is `[]int`. With `E` equal to `int`, `E comparable` supplies the separate requirement that elements support equality.

**Answer 4.** The benchmark checks only missing-target searches. The correctness test checks fixed expectations for nil, empty, ordinary, absent, duplicate, and defined-slice inputs; a timing sample can't supply that evidence.

## Carry forward: choosing not to add an abstraction

Use `slices.Index` for ordinary first-match search. The measurements don't give a reason to add a wrapper or build a different data structure. If a new workload does justify changing the structure, establish its behavior first and test how it works with the rest of the program separately.

In [Channels, goroutines, and joins](14-channels-goroutines-and-joins.md), the contract shifts from which index comes back to what gets communicated and when work is complete. Keep the same habit: say what would count as evidence before running the program, then check what the run actually established.
