# Chapter 10 — Functions, defer, and file ownership

[Course index](README.md) · Previous: [Variadics and error contracts](09-variadics-and-error-contracts.md)

## Prerequisites and route

Bring the previous chapter's distinction between receiving an error and deciding what to do with it. Also recall lexical scope, assignment to an existing variable, pointer copying, and ordinary function calls. A copied pointer can still reach the same object; an `error` is an ordinary result, not an automatic interruption.

Goals 071–076 connect three questions: **what operation is stored, when does it read its inputs, and who is responsible for cleanup?** We move from function values to closures, separate deferred argument evaluation from deferred execution, then use those rules to close a successfully opened file on either ordinary return path. Finally, failed acquisition shows when there is no resource to clean up.

## Replay discipline

Start every command below at the repository root, using installed **Go 1.27 or newer**. `GOTOOLCHAIN=local` selects the installed toolchain rather than an automatic toolchain download. The environment prefix is POSIX shell notation; on other shells use the native syntax for setting that environment variable.

Predict before each run. All controlled changes below are **disposable hypothetical edits**: make each one separately in a disposable copy, repeat that lesson's exact command, inspect stdout, stderr, and exit status, then rerun the unchanged baseline. Never alter the baseline or combine changes. These finite, nonblocking programs need no external timeout and have no named test selectors.

All baseline and prescribed changed runs shown here exit 0 with empty stderr. Output blocks show exact program stdout, including a newline after each line. A handled acquisition failure is not a compile failure, vet rejection, test assertion failure, panic, blocking experiment, or race report. No such negative execution is prescribed in this chapter.

## 1. Storing an operation is not executing it

Read [Goal 071](../goals/071-function-value.md) and its [source](../lessons/071-function-value/main.go). Function declaration extract:

```go
func double(n int) int { return n + n }
```

Call-site extract:

```go
	f := double
	fmt.Println(f(2))
```

`double` supplies a function value of type `func(int) int`. Initializing `f` stores that value; it does not call the function. The parentheses in `f(2)` perform the call, giving the parameter `n` the value 2. This does not require capturing any enclosing variable.

**Predict:** does assigning `double` to `f` produce any output? What does the later call return?

```sh
GOTOOLCHAIN=local go run ./lessons/071-function-value/main.go
```

Expected stdout:

```text
4
```

**Disposable hypothetical edit:** change only `f(2)` to `f(5)`. The command prints `10`. The function body and stored operation are unchanged; the input changes the addition from `2 + 2` to `5 + 5`.

The function-value rule has a boundary: a function type's zero value is nil, and calling a nil function value panics. That is a language boundary described by the linked source and goal, not a failure exercised by this variation. The baseline initializes `f` with a callable value.

## 2. A closure keeps access to a variable

[Goal 072](../goals/072-captured-variable.md) and its [source](../lessons/072-captured-variable/main.go) add an enclosing binding. Extract:

```go
	n := 2
	f := func() int { return n }
	// Assignment updates the same n; f() reads it at call time, not creation.
	// Changing only this assignment to n = 9 makes the call return 9 instead of 5.
	n = 5
	fmt.Println(f())
```

**Predict:** will the call return the value present when the function literal was evaluated, or the value present when its body executes?

```sh
GOTOOLCHAIN=local go run ./lessons/072-captured-variable/main.go
```

It prints `5`. Trace the dependencies:

1. `n := 2` creates the binding.
2. Evaluating the function literal creates a closure whose body can access that binding. It does not yet execute `return n`.
3. `n = 5` assigns to the same variable; it does not create a replacement inner binding.
4. `f()` executes the body, reads the current `n`, and returns 5.

**Disposable hypothetical edit:** change only the later assignment to `n = 9`. The output becomes `9`. This isolates the later read: the initial value and function literal remain unchanged.

“Captured” therefore does not mean “frozen scalar snapshot.” The example has one variable and sequential execution; it establishes no goroutine, synchronization, or loop-capture behavior.

## 3. Defer separates registration from invocation

Now read [Goal 073](../goals/073-deferred-arguments.md) and its [source](../lessons/073-deferred-arguments/main.go). Registration extract:

```go
	n := 2
	// Spec: Defer statements; Calls. The argument n is evaluated now (2);
	// invocation waits until main returns, rather than reading n again then.
	// A closure reading n later would be a distinct experiment.
	defer fmt.Println(n)
```

The rest of `main` assigns 5 to `n` and prints it normally. **Predict both output lines before running:** does the deferred call print 2 or 5, and which call prints first?

```sh
GOTOOLCHAIN=local go run ./lessons/073-deferred-arguments/main.go
```

Expected stdout:

```text
5
2
```

The key is to separate two events. At the `defer` statement, Go evaluates the function value and arguments and saves them for the deferred call. Here the argument expression `n` supplies 2. The invocation waits until the surrounding function returns. Meanwhile, the ordinary assignment changes `n` to 5 and the ordinary print executes immediately. Returning from `main` invokes the deferred print with its already-evaluated argument.

**Disposable hypothetical edit:** change only the initial declaration from `n := 2` to `n := 3`. Expected stdout:

```text
5
3
```

The later assignment still makes the immediate print produce 5. Only the saved argument differs. The nearby explanatory comment describes the baseline; it does not override the edited expression.

Do not substitute a closure reading `n` later for this controlled change. That would change the operation being deferred and move the read into a function body, a distinct experiment. The contrast with Goal 072 is precisely the difference between an argument evaluated during registration and a variable read during later body execution. Neither example requires named results or panic/recover.

## 4. Return paths share a last-in-first-out cleanup order

Read [Goal 074](../goals/074-defer-return-order.md) and its [source](../lessons/074-defer-return-order/main.go). Registration extract:

```go
	defer fmt.Println(1)
	defer fmt.Println(2)
```

Both statements execute before the `early` branch. The baseline sets `early := false`, passes the branch, and prints 3. **Predict:** does deferred work run in source order or reverse registration order?

```sh
GOTOOLCHAIN=local go run ./lessons/074-defer-return-order/main.go
```

Expected stdout:

```text
3
2
1
```

Think of each executed defer as adding pending work. The first registers print 1; the second registers print 2. After print 3, reaching the end of `main` returns from it. The most recently registered call runs first, then the earlier one.

**Disposable hypothetical edit:** change only `early := false` to `early := true`. Output becomes:

```text
2
1
```

The explicit `return` skips print 3 but not the two defers already registered. This is why cleanup can be placed near acquisition rather than copied into every ordinary return branch.

The boundary is the **surrounding function**, not a block or loop iteration. As the linked source notes, a long loop can accumulate deferred calls until that function returns. This example proves the ordinary return ordering; it is not a general demonstration of abnormal termination behavior.

## 5. Ownership: one successful acquisition, one designated closer

[Goal 075](../goals/075-owned-file-cleanup.md) brings these rules together in its [source](../lessons/075-owned-file-cleanup/main.go), using the supplied [fixture](../lessons/075-owned-file-cleanup/fixture.txt). The program calls `os.Open` with `"lessons/075-owned-file-cleanup/fixture.txt"`. This path is relative to the repository root, **not** to the source file. Keep the root working directory.

Before running, follow the acquisition check. If `os.Open` returns a non-nil error, `main` prints an open-failure report and returns without transferring ownership. After success, it creates `state := cleanupState{}` and calls `useOwned(f, early, &state)`.

The helper is the sole closer by an explicit **caller/helper convention**. Go's type system does not invalidate the caller's pointer or enforce unique ownership. The caller retains `f` only for a closed-state check, not for another `Close`. Explicit release, not garbage collection, is the protocol.

The helper's deferred closure is this extract:

```go
	defer func() {
		state.calls++
		state.err = f.Close()
	}()
```

Here the deferred call has no explicit arguments. Its body later accesses the helper's `f` and `state` bindings. The copied pointers reach the same file and the caller-owned state. This is the closure mechanism from Goal 072 combined with the return timing from Goals 073–074, not named-return scaffolding.

**Predict:** when `useOwned` returns normally, can the caller immediately inspect the completed cleanup, and does a count of one alone prove success?

```sh
GOTOOLCHAIN=local go run ./lessons/075-owned-file-cleanup/main.go
```

Baseline stdout:

```text
normal
close true 1
closed true
```

Worked trace:

1. Opening the fixture read-only succeeds; ownership transfers to the helper.
2. The helper registers its closure, prints `normal`, and reaches its end.
3. Before the caller resumes, the closure increments `state.calls` and stores the **actual** result of `f.Close()` in `state.err`.
4. The caller prints whether that error is nil and the number of calls. Thus `close true 1` means one attempt whose recorded result was success, not merely one attempt.
5. A subsequent one-byte `Read` fails. `errors.Is(err, os.ErrClosed)` classifies the error through wrapping, yielding `closed true` without relying on a full diagnostic string.

**Disposable hypothetical edit:** change only `early := false` to `early := true`. Output becomes:

```text
early
close true 1
closed true
```

The path label changes, but the registered closure still runs before return. Together the two runs verify this helper's normal and early ordinary paths. They do not establish that every possible file close succeeds. The count, actual close result, and closed-state check provide different pieces of evidence.

## 6. Failed acquisition creates no cleanup responsibility

Read [Goal 076](../goals/076-failed-acquisition.md), its [source](../lessons/076-failed-acquisition/main.go), and its [fixture](../lessons/076-failed-acquisition/fixture.txt). This self-contained program uses the same small `cleanupState` design. Its helper registers a closure that records one `Close` result, then returns immediately. The caller checks `state.err` before reporting the count.

**Predict:** on successful acquisition, is cleanup complete even though the helper has no other work?

```sh
GOTOOLCHAIN=local go run ./lessons/076-failed-acquisition/main.go
```

Expected stdout:

```text
acquired true
close calls 1
```

**Disposable hypothetical edit:** change only the fixture basename in the open path to `missing.txt`, which must be absent in the disposable copy. Keep the directory portion unchanged. Repeat the same root command. Expected stdout:

```text
acquired false
close calls 0
```

This is not Goal 075's early return after success. The open fails **before** helper invocation, so no cleanup is registered and no acquired file exists to transfer. The caller neither uses nor closes the failed handle. The zero count reflects that control flow; no attempt was made and silently ignored.

The program uses `errors.Is(err, os.ErrNotExist)` rather than matching message text. Other environmental errors take a separate verification-failure path, printing an unexpected-error report and exiting nonzero. Their full diagnostics are environment-dependent. Even the missing-file classification must be interpreted with the intended working directory: accidentally running outside the root could make the baseline fixture unavailable and would not verify the planned baseline.

## Comprehension checks

1. **Why does the closure print 5 while the deferred argument prints 2?** In [072 source](../lessons/072-captured-variable/main.go)/[goal](../goals/072-captured-variable.md), the closure reads the shared variable when called. In [073 source](../lessons/073-deferred-arguments/main.go)/[goal](../goals/073-deferred-arguments.md), `n` is evaluated as an argument during registration. Delaying invocation does not delay that argument evaluation.
2. **Does an early return discard pending defers?** No. In [074 source](../lessons/074-defer-return-order/main.go)/[goal](../goals/074-defer-return-order.md), both were registered before the branch, so both run in reverse order. Only the ordinary print is skipped.
3. **Could `calls == 1` alone establish successful cleanup?** No. [075 source](../lessons/075-owned-file-cleanup/main.go)/[goal](../goals/075-owned-file-cleanup.md) separately records the actual `Close` error and classifies a later read as closed. An attempted operation and its successful result are different facts.
4. **Why not give the failed-open handle to the helper for consistency?** [076 source](../lessons/076-failed-acquisition/main.go)/[goal](../goals/076-failed-acquisition.md) transfers ownership only after success. Failed acquisition creates no resource requiring release; the zero-call path is intentional, not missing cleanup.

You now have a sequential model of stored operations, captured bindings, deferred calls, and explicit ownership. The next topic changes the organizational boundary: how selected files, packages, modules, imports, and exported names fit together.
