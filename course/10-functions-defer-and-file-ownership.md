# Chapter 10 — Functions, defer, and file ownership

[Course index](README.md) · Previous: [Variadics and error contracts](09-variadics-and-error-contracts.md) · Next: [Packages, modules, and exports](11-packages-modules-and-exports.md)

## Prerequisites and route

**How can you tell what a function will do now, what it will do later, and who must make sure an opened file gets closed?** Last chapter, you checked an `error` before using a function’s other result. Here that check also tells you whether there’s a resource to release at all.

You’ll need ordinary function calls and returns, `if`, the difference between declaring with `:=` and updating with `=`, and the idea of lexical scope: the source text around a variable determines where its name is visible. Recall that copying a pointer does not copy the object it points to, and that a non-nil `error` is a value the program must act on, not an automatic interruption. You don’t need prior experience with closures, `defer`, or files.

## Replay discipline

Use **Go 1.27 or newer**. Run each command from the repository root—the directory containing `go.mod`—in a [practice copy](README.md#create-a-disposable-practice-checkout). This matters especially for the file paths in lessons 5 and 6: they’re resolved from your working directory, not from the directory containing `main.go`.

Compare each prediction with the output before trying the replacement in your copy. Start each experiment from the original lines. The historical runs below used Go 1.27.3.

## 1. Storing an operation is not executing it

A declared function can be used as a value. The type `func(int) int` means “takes one `int` and returns one `int`.” The name `double` without parentheses supplies such a value; `f := double` stores it under another name. A call is a separate operation: in `f(2)`, the parentheses invoke the stored function and pass `2` as the parameter `n`. See [Function types](https://go.dev/ref/spec#Function_types) and [Calls](https://go.dev/ref/spec#Calls) in the Go specification.

[071-function-value/main.go](../lessons/071-function-value/main.go)

```go
func double(n int) int { return n + n }

func main() {
	// A non-nil function value can be called; the zero value is nil and calling it panics.
	f := double
	fmt.Println(f(2))
}
```

**Predict:** Does storing `double` print anything by itself? What integer will `fmt.Println` receive from the call?

```sh
go run ./lessons/071-function-value/main.go
```

Recorded stdout:

```text
4
```

Only the `Println` call produces output. To supply its argument, Go first calls `f`, which returns `2 + 2`.

Try passing a different input without changing which operation `f` stores.

In [071-function-value/main.go](../lessons/071-function-value/main.go)

**Original region**

```go
	fmt.Println(f(2))
```

**Replacement region**

```go
	fmt.Println(f(5))
```

**Predict:** With the replacement, what value does `n` receive, and what number will be printed?

Recorded stdout:

```text
10
```

The same body now adds `5 + 5`. Both runs assign a callable value to `f`. An uninitialized variable of this function type would instead have the zero value `nil`; calling it would panic. That boundary isn’t part of the experiment.

## 2. A closure keeps access to a variable

A *function literal* writes a function directly as an expression, without giving it a declared name. Here `func() int { return n }` takes no arguments and returns an integer. It is a *closure*: its body can access `n` from the surrounding function. In this example, *capturing* means keeping access to the variable itself, not copying the integer it held when the literal was evaluated. See [Function literals](https://go.dev/ref/spec#Function_literals) in the Go specification.

[072-captured-variable/main.go](../lessons/072-captured-variable/main.go)

```go
func main() {
	n := 2
	f := func() int { return n }
	// Assignment updates the same n; f() reads it at call time, not creation.
	n = 5
	fmt.Println(f())
}
```

**Predict:** `n` starts at 2 and is assigned 5 before `f()` runs. Which value will the body read, and why?

```sh
go run ./lessons/072-captured-variable/main.go
```

Recorded stdout:

```text
5
```

Evaluating the literal creates the function value but doesn’t execute `return n`. The plain assignment `n = 5` updates the same variable. When `f()` runs the body, it reads that variable’s current value.

Keep the initializer and function literal fixed, and change just the later assignment.

In [072-captured-variable/main.go](../lessons/072-captured-variable/main.go)

**Original region**

```go
	n = 5
```

**Replacement region**

```go
	n = 9
```

**Predict:** What will `f()` return now? Which line of the program determines the value that the body reads?

Recorded stdout:

```text
9
```

The call sees the later assignment, just as before. This example is sequential and uses one captured variable; it doesn’t tell you how concurrent reads and writes or loop variables behave.

## 3. Defer separates registration from invocation

A `defer` statement takes a call and splits it into two events. When execution reaches the statement, Go evaluates the function value and its arguments and saves them. That’s *registration*. The actual call, or *invocation*, waits until the surrounding function is returning. Compare the rules in [Defer statements](https://go.dev/ref/spec#Defer_statements) with the closure you just traced: reading a variable as an argument is different from reading it inside a function body.

[073-deferred-arguments/main.go](../lessons/073-deferred-arguments/main.go)

```go
func main() {
	n := 2
	// The argument is evaluated when the deferred call is registered.
	defer fmt.Println(n)

	n = 5
	fmt.Println(n)
}
```

**Predict:** Which print runs first? For the deferred print, does `n` supply its value before or after `n = 5`?

```sh
go run ./lessons/073-deferred-arguments/main.go
```

Recorded stdout:

```text
5
2
```

Registration saves the argument `2`. The ordinary print runs after the assignment to `5`. As `main` returns, the deferred print uses the saved argument; it doesn’t look up `n` again.

Change the initial value to see whether it affects the immediate call, the deferred call, or both.

In [073-deferred-arguments/main.go](../lessons/073-deferred-arguments/main.go)

**Original region**

```go
	n := 2
```

**Replacement region**

```go
	n := 3
```

**Predict:** With this initializer and the same later assignment, what two lines will print, in order?

Recorded stdout:

```text
5
3
```

The later assignment still controls the immediate print. Only the saved argument changes. A deferred closure whose body reads `n` would move the read into that body, like `f()` in lesson 2; that’s a different mechanism, not the edit here.

## 4. Return paths share a last-in-first-out cleanup order

When a function has several pending deferred calls, Go invokes the most recently registered one first. This is *last in, first out*: here the call supplied with `2` is registered after the call supplied with `1`. Both registrations come before the `if`. The bare `return` exits `main` early; if it’s skipped, reaching the closing brace also returns from `main`. See [Defer statements](https://go.dev/ref/spec#Defer_statements).

[074-defer-return-order/main.go](../lessons/074-defer-return-order/main.go)

```go
func main() {
	// Defers belong to the enclosing function, even when registered inside a loop.
	defer fmt.Println(1)
	defer fmt.Println(2)

	early := false
	if early {
		return
	}
	fmt.Println(3)
}
```

**Predict:** With `early` false, which print is immediate, and in what order do the two pending prints run?

```sh
go run ./lessons/074-defer-return-order/main.go
```

Recorded stdout:

```text
3
2
1
```

The ordinary print runs before `main` starts returning. The two deferred calls then run in reverse registration order.

Try taking the other branch while leaving both registrations in place.

In [074-defer-return-order/main.go](../lessons/074-defer-return-order/main.go)

**Original region**

```go
	early := false
```

**Replacement region**

```go
	early := true
```

**Predict:** Which print does the explicit `return` skip? Does it change the order of any prints that still run?

Recorded stdout:

```text
2
1
```

The branch skips the ordinary print but doesn’t cancel already registered work. This is why one defer near a successful acquisition can cover more than one return path. The boundary is the surrounding **function**, not the nearest block or a single loop iteration. Reaching a defer repeatedly in a loop can accumulate pending calls until that function returns. These runs show ordinary returns, not abnormal termination.

## 5. Ownership: one successful acquisition, one designated closer

To *acquire* a resource here means to open a file successfully. [`os.Open`](https://pkg.go.dev/os#Open) opens a file read-only and returns a `*os.File` (a pointer to a file handle) and an `error`. On success, the program must arrange to release the handle with [`(*os.File).Close`](https://pkg.go.dev/os#File.Close). *Ownership* here means responsibility for that call. The caller and helper agree that `useOwned` is the sole closer. Go does not enforce that convention: passing the pointer neither copies the file nor prevents the caller from using its pointer again. Explicit `Close`, not garbage collection, is the release protocol.

The program opens `lessons/075-owned-file-cleanup/fixture.txt` from the root. The fixture need only be available to open; the program does not depend on its contents.

[075-owned-file-cleanup/fixture.txt](../lessons/075-owned-file-cleanup/fixture.txt)

```text
sample
```

The `cleanupState` struct groups an `error` field and an integer count. The empty struct literal `cleanupState{}` gives both fields their zero values: `nil` and `0`. Passing `&state` gives the helper the address of that struct, so `state.calls++` adds one to the caller’s count and `state.err = f.Close()` stores the actual result where the caller can see it. Go lets you select fields with `.` through a pointer to a struct; see [Selectors](https://go.dev/ref/spec#Selectors).

The helper uses `defer func() { ... }()`: the final `()` makes the literal a call with no explicit arguments. Registration saves that closure; its body doesn’t run yet. The body later uses the helper’s `f` and `state` parameters, which hold pointers to the same file and state the caller can access.

[075-owned-file-cleanup/main.go](../lessons/075-owned-file-cleanup/main.go)

```go
type cleanupState struct {
	err   error
	calls int
}

// Ownership is a caller/helper convention: this helper is the sole closer.
// Explicit Close, not garbage collection, is the release protocol.
func useOwned(f *os.File, early bool, state *cleanupState) {
	// Go runs this closure on both ordinary return paths, before the caller resumes.
	// Captured pointers reach the same file and caller-owned state; no named results.
	defer func() {
		state.calls++
		state.err = f.Close()
	}()
	if early {
		fmt.Println("early")
		return
	}
	fmt.Println("normal")
}
```

After the helper returns, the caller checks cleanup in two ways. It compares the recorded error with `nil` and reports the count. It also probes the closed handle without closing it again: `make([]byte, 1)` creates a one-byte slice for [`(*os.File).Read`](https://pkg.go.dev/os#File.Read). `Read` returns a byte count and an error; `_` discards the count because only the error matters here. [`errors.Is`](https://pkg.go.dev/errors#Is) checks whether that error matches [`os.ErrClosed`](https://pkg.go.dev/os#ErrClosed), including through wrapping, rather than comparing diagnostic text. If `Open` fails, the earlier branch reports the error and returns without calling the helper.

[075-owned-file-cleanup/main.go](../lessons/075-owned-file-cleanup/main.go)

```go
func main() {
	// os.Open opens read-only; this fixture path is relative to the repository root.
	// Check acquisition before transferring ownership or registering cleanup.
	f, err := os.Open("lessons/075-owned-file-cleanup/fixture.txt")
	if err != nil {
		fmt.Println("open failed", err)
		return
	}

	early := false
	state := cleanupState{}
	useOwned(f, early, &state)
	// Report the actual Close error (nil means success), not just the call count.
	fmt.Println("close", state.err == nil, state.calls)
	// Retain f only to verify closure, never to close it again. The os contract
	// makes Read after Close fail; errors.Is classifies ErrClosed through wrapping.
	buf := make([]byte, 1)
	_, err = f.Read(buf)
	fmt.Println("closed", errors.Is(err, os.ErrClosed))
}
```

**Predict:** With `early` false and the fixture available, which path label will appear? Will the caller see the deferred changes to `state` immediately after `useOwned` returns, and what do you expect the read check to report?

```sh
go run ./lessons/075-owned-file-cleanup/main.go
```

Recorded stdout:

```text
normal
close true 1
closed true
```

The helper prints its path label, then runs its deferred closure before the caller resumes. `close true 1` records two distinct facts: there was one attempt and `Close` returned `nil`. `closed true` separately shows that the subsequent read failed with an error classifiable as `os.ErrClosed`. A count of one by itself wouldn’t tell you whether the attempt succeeded.

Now take the helper’s early return after successful acquisition.

In [075-owned-file-cleanup/main.go](../lessons/075-owned-file-cleanup/main.go)

**Original region**

```go
	early := false
```

**Replacement region**

```go
	early := true
```

**Predict:** Does the early return happen before or after registration? Which of the three output lines should change?

Recorded stdout:

```text
early
close true 1
closed true
```

Only the path label changes. Both ordinary paths run the same registered closure before handing control back to the caller. The two runs show successful cleanup for this fixture on those paths; they don’t establish that every `Close` succeeds.

## 6. Failed acquisition creates no cleanup responsibility

The next program opens a different fixture, `lessons/076-failed-acquisition/fixture.txt`, also relative to the root.

[076-failed-acquisition/fixture.txt](../lessons/076-failed-acquisition/fixture.txt)

```text
sample
```

The helper again records one attempted close and its result. Here it has no work after registration: it reaches the end of the function right away. The caller starts with zeroed state and transfers ownership only after `Open` succeeds.

[076-failed-acquisition/main.go](../lessons/076-failed-acquisition/main.go)

```go
type cleanupState struct {
	err   error
	calls int
}

func useOwned(f *os.File, state *cleanupState) {
	// After successful transfer, this helper is the sole closer.
	// The deferred closure runs on return and records the actual Close result.
	defer func() {
		state.calls++
		state.err = f.Close()
	}()
}
```

The failure branch uses `errors.Is` to check for [`os.ErrNotExist`](https://pkg.go.dev/os#ErrNotExist). The `!` operator negates that check: if the open error does **not** match, the program reports an unexpected error and calls [`os.Exit(1)`](https://pkg.go.dev/os#Exit), which terminates immediately with status 1 rather than returning from `main`. The success branch calls the helper, then likewise exits with status 1 if the recorded close error is non-nil. Neither of those unexpected-error branches is exercised in the recorded runs.

[076-failed-acquisition/main.go](../lessons/076-failed-acquisition/main.go)

```go
func main() {
	state := cleanupState{}
	// The read-only fixture path is relative to the repository root.
	f, err := os.Open("lessons/076-failed-acquisition/fixture.txt")
	if err != nil {
		// errors.Is recognizes os.ErrNotExist through the open error's wrapping.
		if !errors.Is(err, os.ErrNotExist) {
			fmt.Println("unexpected open error", err)
			os.Exit(1)
		}
		// Failed acquisition creates no owned resource: do not use or close f.
		fmt.Println("acquired", false)
		fmt.Println("close calls", state.calls)
		return
	}
	// Check success before transferring ownership and registering cleanup.
	fmt.Println("acquired", true)
	useOwned(f, &state)
	if state.err != nil {
		fmt.Println("close failed", state.err)
		os.Exit(1)
	}
	fmt.Println("close calls", state.calls)
}
```

**Predict:** If `Open` succeeds, does a helper with nothing after its `defer` still attempt a close? What count can the caller report if `Close` succeeds?

```sh
go run ./lessons/076-failed-acquisition/main.go
```

Recorded stdout:

```text
acquired true
close calls 1
```

Even an immediate return at the end of the helper runs the pending closure. The caller reports the count only after checking the recorded `Close` result. Unlike lesson 5, this program doesn’t probe the handle with a read afterward.

Now change only the basename. Make sure `lessons/076-failed-acquisition/missing.txt` is absent in the practice copy and keep the working directory at the root.

In [076-failed-acquisition/main.go](../lessons/076-failed-acquisition/main.go)

**Original region**

```go
	f, err := os.Open("lessons/076-failed-acquisition/fixture.txt")
```

**Replacement region**

```go
	f, err := os.Open("lessons/076-failed-acquisition/missing.txt")
```

**Predict:** If `Open` fails with an error matching `os.ErrNotExist`, which branch runs? What count will it report, and will `main` return normally or exit with status 1?

Recorded stdout:

```text
acquired false
close calls 0
```

This return happens **before** any ownership transfer. The helper is never called, no cleanup is registered, and there is no acquired file to use or close. The zero means no attempt was made, not that a close error was ignored. This is a handled program outcome, not a build or runtime failure. Running outside the root could also make a relative path unavailable, but that would not verify the intended comparison with the baseline.

## Comprehension checks

1. In lesson 1, what does `f := double` do that `f(2)` does not, and what does `f(2)` do that the assignment does not?
2. In lessons 2 and 3, `n` starts at 2 and becomes 5. When does each program read `n` for the closure call or the deferred print?
3. In lesson 4’s early-return alternative, which operation is skipped, and what determines the order of the remaining calls?
4. In lesson 5, what does each of the count, the recorded close error, and the read check tell you? When is the caller able to inspect them?
5. In lesson 6, why is zero close calls the right count when the fixture is missing? Why is that branch different from an early return in lesson 5?

**Answer 1.** The assignment stores a function value under the name `f` without running the body. The call passes `2` to the stored function and runs the body to obtain a result.

**Answer 2.** The closure reads `n` when its body runs, after the assignment. The deferred print reads `n` as an argument at registration; only the invocation is delayed.

**Answer 3.** The ordinary print of `3` is skipped. Both deferred calls were already registered, so the one with argument `2` runs before the one with argument `1`.

**Answer 4.** The count records attempts, the stored error tells whether the attempted close succeeded, and the later read checks whether the handle rejects the read with a closed-file error. The helper’s defer finishes before the caller resumes: the caller can inspect the count and close result immediately, then make the read check itself.

**Answer 5.** The missing-file branch never acquires a handle, never calls the helper, and leaves the count untouched. Lesson 5’s early return is inside the helper, after acquisition and registration, so cleanup is already pending.

You can now trace a responsibility across a call: check acquisition, assign one closer, and know when its deferred work finishes. The [next chapter](11-packages-modules-and-exports.md) changes the boundary from caller and helper to packages: which files belong together, how modules locate packages, and which names other packages can use.
