# Chapter 13 — Generics, library choice, and benchmarks

[Course index](README.md) · Previous: [Testing, vet, and executable evidence](12-testing-vet-and-executable-evidence.md) · Next: [Channels, goroutines, and joins](14-channels-goroutines-and-joins.md)

## Prerequisites: establish behavior before generalizing

You need loops, early returns, slice indexing and `range`, defined types versus aliases, and Chapter 12's table-test discipline. In particular, distinguish an executed assertion failure from rejection before the test body runs. This chapter follows one operation through six questions: what is its contract, what varies by type, which operations are permitted, does the library already provide it, how do we read its signature, and what can measurement establish?

Use installed **Go 1.27 or newer**, starting every command at the **repository root**. `GOTOOLCHAIN=local` selects the installed toolchain without automatic toolchain downloading. The prefix uses POSIX shell syntax; other shells require their own environment-variable syntax. The named tests are the observation points: Goals 083–087 have empty, silent `main` functions, and Goal 088 is package `search`, not an application.

Before each run, predict the result. All controlled variants below are **disposable hypothetical edits**, made only in a disposable copy. Keep the baseline unchanged, repeat the exact relevant command after the edit, inspect its exit status directly, and rerun the unchanged baseline. Successful baseline tests below exit 0 with empty stderr. Harness markers are excerpts; durations and diagnostic locations vary. A zero exit without the intended test or benchmark running is not success.

## 1. The contract includes *earliest*

Read [Goal 083](../goals/083-first-match-search.md), its [implementation](../lessons/083-first-match-search/main.go), and [TestFirstMatch](../lessons/083-first-match-search/main_test.go). Searching is not merely asking whether an element exists. `Index` returns its **earliest index**, or `-1` when absent, without changing elements.

Implementation extract:

```go
	for i := 0; i < len(values); i++ {
		// No element before i matched; returning here preserves the first match.
		if values[i] == target {
			return i
		}
	}
	// Exhaustion, including an empty slice, means there was no match.
	return -1
```

Trace `[4,7,4]` with target 4. At index 0, equality succeeds and the function returns immediately. Index 2 is never examined. With target 8, indices 0, 1, and 2 all fail; reaching the end produces `-1`. With an empty slice the loop body never executes, so the same return handles absence.

The invariant explains *why* the returned index is earliest: before each comparison, no earlier examined element matched. Sequential traversal plus immediate return preserves that property. Returning any matching index would be a different contract.

**Predict:** the focused probe returns 0, and the fixed empty, absent, and duplicate cases pass.

```sh
GOTOOLCHAIN=local go test -v -count=1 -timeout=10s -run '^TestFirstMatch$' ./lessons/083-first-match-search
```

The observed run reports `TestFirstMatch` passing. In a disposable copy, change only `probeTarget, probeWant := 4, 0` to `probeTarget, probeWant := 8, -1`. Repeat that command: it also passes, exit 0. Unlike a regression experiment, this changes the query and its paired answer together. The fixed table remains an independent guard against accidentally changing the underlying contract.

## 2. Generalize the operation, not its meaning

[Goal 084](../goals/084-generic-search.md) supplies the same search in [main.go](../lessons/084-generic-search/main.go), tested for integers and strings by [TestGenericIndex](../lessons/084-generic-search/main_test.go). Function extract:

```go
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

Read the two parameter lists separately. Square brackets declare a **type parameter** `T` with a constraint; parentheses declare ordinary values. Both the slice elements and target have type `T`, while the result remains an integer index. At the integer call the arguments infer `T` as `int`; at the string call they infer `string`. This is not a slice of interface values: each call still searches its concrete element type.

The common requirement is equality, not ordering or arithmetic. For `["a","b","a"]` and target `"a"`, comparison at index 0 succeeds exactly as in the integer trace. Generalization replaces otherwise repeated implementations without weakening “first match.”

**Predict:** both probes and both fixed tables pass.

```sh
GOTOOLCHAIN=local go test -v -count=1 -timeout=10s -run '^TestGenericIndex$' ./lessons/084-generic-search
```

The observed result is a pass, exit 0. The controlled edit changes only the string probe's `probeTarget, probeWant := "a", 0` to `probeTarget, probeWant := "z", -1`. Repeating the command passes too: three failed equalities lead to `-1`. The integer probe and fixed edge cases remain unchanged.

## 3. A constraint grants permission inside the body

[Goal 085](../goals/085-constraint-permission.md), its [generic implementation](../lessons/085-constraint-permission/main.go), and [TestConstraint](../lessons/085-constraint-permission/main_test.go) isolate the reason for `comparable`. A generic function must be valid under its declared constraint, not merely happen to work for the calls currently in its test file.

**Predict:** integer and string cases, including nil and empty slices, compile and pass with `T comparable`.

```sh
GOTOOLCHAIN=local go test -v -count=1 -timeout=10s -run '^TestConstraint$' ./lessons/085-constraint-permission
```

They do. Now, only in a disposable copy, replace `comparable` with `any` in the function declaration and repeat the command. Predict before running: will the existing integer calls rescue the body?

No. The observed command exits 1 with a build failure; the compiler rejects `value == target` because arbitrary `T` values need not support equality. The test never runs. This is **compile failure**, not Chapter 12's printf vet rejection, not an executed assertion failure, and not a panic. A constraint both restricts permissible type arguments and authorizes operations on parameter values.

There is a deliberate boundary in [085's source](../lessons/085-constraint-permission/main.go) and [specification](../goals/085-constraint-permission.md): `comparable` is not a universal runtime no-panic promise. Interface type arguments can satisfy this constraint; comparing interface values can still panic when their dynamic values are not comparable. The integer/string tests do not exercise that boundary. Keep it as a caveat, not an extra interface-element experiment or a claim that this baseline panics.

## 4. Compare with a contract, not just another implementation

[Goal 086](../goals/086-library-search.md) compares [custom search](../lessons/086-library-search/main.go) with `slices.Index` in [TestIndexAgreement](../lessons/086-library-search/main_test.go). The library contract is first occurrence or `-1`. The table includes nil, empty, absent, ordinary, and duplicate inputs, using the defined slice type `Numbers`.

Test-body extract:

```go
		custom := Index(tc.s, tc.target)
		library := slices.Index(tc.s, tc.target)
		if custom != tc.want || library != tc.want {
```

Both results must match a fixed expectation. Checking only `custom == library` could allow two wrong results to agree. These cases are evidence of agreement, not an exhaustive proof.

**Predict:** for `Numbers{4,7,4}`, target 4, both return 0.

```sh
GOTOOLCHAIN=local go test -v -count=1 -timeout=10s -run '^TestIndexAgreement$' ./lessons/086-library-search
```

The baseline passes. For the exact controlled edit, initialize `last := -1` before the custom loop, replace its matching `return i` with `last = i`, and replace the final `return -1` with `return last`. Leave the library call and table untouched. This disposable hypothetical edit changes only the custom operation to last-match search.

Trace the duplicate case: index 0 stores 0, index 1 does nothing, index 2 stores 2, and exhaustion returns 2. Repeating the command exits 1 with an **executed assertion failure**. The failure payload, excluding the harness location, is:

```text
duplicate: input [4 7 4], target 4: custom 2, library 0; want 0
```

The changed program compiles; it simply violates the expected behavior. The lesson is not to repair the test to accept 2. For ordinary first-match search, **prefer `slices.Index`**: the custom code adds no justified capability and creates another implementation to maintain.

## 5. Read the two restrictions separately

[Goal 087](../goals/087-underlying-slice-constraint.md) makes the library-shaped signature visible in a minimal [forwarding wrapper](../lessons/087-underlying-slice-constraint/main.go), exercised by [TestDefinedSlice](../lessons/087-underlying-slice-constraint/main_test.go). Declaration extract:

```go
type Numbers []int
```

Function extract:

```go
func Index[S ~[]E, E comparable](s S, target E) int {
	return slices.Index(s, target)
}
```

`S` describes the slice type; `E` describes its element type. `~[]E` admits types whose **underlying type** is `[]E`. Thus `Numbers`, a distinct defined type rather than an alias, qualifies with `E` equal to `int`. Separately, `E comparable` permits element equality. The tilde says nothing about equality and the element constraint says nothing about preserving a named slice type.

**Predict:** searching `Numbers{4,7,4}` for 4 returns 0; all table cases pass.

```sh
GOTOOLCHAIN=local go test -v -count=1 -timeout=10s -run '^TestDefinedSlice$' ./lessons/087-underlying-slice-constraint
```

They pass. In the disposable hypothetical edit, remove only `~`, leaving `S []E`. Repeating the command exits 1 during compilation: the distinct `Numbers` type does not satisfy the exact `[]int` constraint. No assertion executes. This narrows a constraint's type set; it is not an element conversion or runtime failure. The wrapper is a **signature probe**, not a recommended layer over `slices.Index`.

## 6. Measure a specified workload, not “search speed”

[Goal 088](../goals/088-benchmark-search.md) retains [the generic operation](../lessons/088-benchmark-search/search.go), with correctness and measurement in [search_test.go](../lessons/088-benchmark-search/search_test.go). Run **TestIndexContract before measurement**: it checks both implementations against fixed results, including duplicate and defined-slice cases.

```sh
GOTOOLCHAIN=local go test -v -count=1 -timeout=10s -run '^TestIndexContract$' ./lessons/088-benchmark-search
GOTOOLCHAIN=local go test -run '^$' -bench '^BenchmarkIndex$' -benchmem -benchtime=200ms -count=5 -timeout=60s ./lessons/088-benchmark-search
```

The second command deliberately selects no ordinary tests; it cannot replace the first. It selects `BenchmarkIndex`, including `custom` and `standard` sub-benchmarks, collecting **five 200ms samples** per implementation with allocation statistics.

Before observation, inspect the workload: `inputSize` is 8, elements are initialized to their indices, and target is `-1`. Absence forces the custom search to examine all eight elements. Both sub-benchmarks receive identical inputs. Allocation and initialization happen outside the measured loop. Custom sub-benchmark extract:

```go
	b.Run("custom", func(b *testing.B) {
		for b.Loop() {
			if got := Index(values, target); got != -1 {
				b.Fatalf("Index = %d, want -1", got)
			}
		}
	})
```

`B.Loop` manages iteration and timing; setup before it is excluded, and the loop form protects measured work from being fully optimized away. Each result is checked. The measured body therefore includes result checking as well as the search—it is not an abstract cost of equality alone.

**Predict:** correctness passes, both searches return `-1`, and benchmarks succeed; predict no timing winner. The controlled edit changes only `const inputSize = 8` to `const inputSize = 1024` in a disposable copy. Repeat both exact commands. Correctness and benchmarks still pass. The custom operation now makes 1024 comparisons rather than 8: 128 times as many. That does **not** guarantee a 128-fold timing ratio.

### Retained observations, not a new winner

The retained local observations used Go 1.27.3, darwin/arm64, Apple M3 Pro. All samples below are ns/op, in recorded order; **every sample reported 0 B/op and 0 allocs/op**. Both the controlled run and unchanged-baseline recheck succeeded.

| Run and size | Custom: five samples | Standard: five samples |
| --- | --- | --- |
| Baseline, 8 | 3.815, 3.582, 3.486, 3.472, 3.479 | 3.477, 3.467, 3.512, 3.468, 3.486 |
| Disposable change, 1024 | 280.9, 261.7, 262.4, 261.9, 261.7 | 264.0, 261.5, 261.8, 262.3, 345.6 |
| Baseline recheck, 8 | 3.797, 3.711, 3.485, 3.470, 3.467 | 3.468, 3.717, 3.715, 3.716, 3.492 |

These are **retained local observations only, not a new winner**. The 345.6 sample must not be silently discarded, nor may the recheck's variation be treated as a source change. Five samples expose variability but do not establish statistical decisiveness. Zero measured allocations does not mean setup allocated nothing. This absent-target integer workload says nothing decisive about other machines, toolchains, hit positions, element types, or a new data structure. Record those boundaries along with measurements, as [Goal 088](../goals/088-benchmark-search.md) requires.

## Comprehension checks

1. **Why doesn't changing 085 to `any` merely fail a test?** The body loses permission to use equality, so compilation fails before [TestConstraint](../lessons/085-constraint-permission/main_test.go) executes. [Goal 085](../goals/085-constraint-permission.md) isolates this static permission.
2. **Why are duplicates essential in 086?** An ordinary single match cannot distinguish first from last. The duplicate case in [the test](../lessons/086-library-search/main_test.go) exposes custom 2 versus required 0, exactly the contrast in [Goal 086](../goals/086-library-search.md).
3. **Does `~[]E` permit incomparable elements?** It describes underlying slice shape, not equality. `E comparable` supplies the separate restriction in [087's wrapper](../lessons/087-underlying-slice-constraint/main.go) and [goal](../goals/087-underlying-slice-constraint.md).
4. **Can a fast benchmark prove the first-match contract?** No. [088's benchmark](../lessons/088-benchmark-search/search_test.go) checks only absent-target results during measurement. `TestIndexContract` checks the behavioral cases first; [Goal 088](../goals/088-benchmark-search.md) keeps those claims separate.

## Carry forward: choosing not to add an abstraction

The evidence supports ordinary `slices.Index`, not a custom structure selected by these timings. Goals 107–108 remain conditional and **unimplemented**: Goal 107 has no accepted evidence-motivated structure protocol, and Goal 108 requires an accepted Goal 107 result plus separately approved composition. This is a reasoned nondecision, not completed code or a failed benchmark contest.

The next topic is concurrency: channel communication, goroutines, and explicit completion. Keep the same discipline—state the contract, predict the observation, and distinguish what the evidence actually establishes.
