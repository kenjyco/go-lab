# 073 · Predict when deferred arguments are evaluated

**Status:** Specification. Replay requires the listed source files.

**Learning outcome:** Distinguish argument evaluation from deferred invocation.

**Prerequisites:** [019 · Define a function with an input and result](019-function-result.md); [020 · Trace value assignment into a parameter](020-parameter-copy.md); [064 · Read a variadic function’s slice parameter](064-variadic-parameter.md); [065 · Expand a slice into a variadic call](065-slice-expansion.md); [066 · Interpret mixed values in an any variadic parameter](066-any-arguments.md); [071 · Call a function stored in a variable](071-function-value.md); [072 · Observe a closure’s access to its enclosing variable](072-captured-variable.md)

**Bounded scope:** No panic/recover or named-result modification. Explore additional concepts separately.

**Source paths:** `lessons/073-deferred-arguments/main.go`. Paths are relative to the repository root. Keep each example self-contained.

**Working directory:** The repository root (or the root of a disposable replay copy).

**Baseline replay — requires the listed sources:**

```sh
GOTOOLCHAIN=local go run ./lessons/073-deferred-arguments/main.go
```

**Baseline prediction:** n=2; defer fmt.Println(n); n=5; fmt.Println(n): `5\n2\n`, exit 0.

**Controlled changed case:** Change only the initial n from 2 to 3: `5\n3\n`, exit 0.

**Changed-case replay:** Repeat the exact baseline command(s) above in the disposable copy after the controlled edit. Source edits and deliberate failures belong only in disposable copies, not the unchanged baseline. Capture each command’s exit status directly; do not hide failures with a successful pipeline or a later command.

**Explanation to establish:** Deferred call arguments are evaluated at the defer statement, while invocation waits until function return. A closure reading n later would be a distinct experiment. Convenience statements are pedagogical inferences from the rule, not assertions about historical design motives.

**Documentation:** Spec: Defer statements; Calls. See the [reference guide](../.context/README.md) for installed documentation and source locations. Language guarantees, library contracts, installed implementation details, and single-run observations are different evidence.

**Verification:** Read the complete example and explain its behavior. Run the baseline and controlled variation from the stated working directory; compare exact stdout, stderr, and exit status with the predictions. For an expected failure, confirm the specified compile, runtime, blocking, or race cause rather than accepting any nonzero exit. Apply source changes only in a disposable copy, then rerun the unchanged baseline. Optional exercises can be explored independently; predictions are not substitutes for observed results.
