# 067 · Represent failure with an error value

**Status:** Specification. Replay requires the listed source files.

**Learning outcome:** Trace the success and failure branches of an (int,error) result.

**Prerequisites:** [021 · Receive multiple result positions](021-multiple-results.md); [022 · Evaluate values before assigning multiple destinations](022-tuple-assignment.md); [023 · Mix existing and new names in a short declaration](023-mixed-short-declaration.md); [024 · Discard a result explicitly](024-discard-result.md); [025 · Choose a branch with a boolean condition](025-boolean-branch.md); [060 · Match a method set to an interface requirement](060-interface-method-set.md); [061 · Separate call convenience from interface satisfaction](061-addressable-method-call.md); [062 · Trace an interface’s dynamic value](062-interface-payload.md); [063 · Distinguish nil interfaces from typed nil payloads](063-typed-nil-interface.md); [064 · Read a variadic function’s slice parameter](064-variadic-parameter.md); [065 · Expand a slice into a variadic call](065-slice-expansion.md); [066 · Interpret mixed values in an any variadic parameter](066-any-arguments.md)

**Bounded scope:** No concrete error type design or wrapping. Explore additional concepts separately.

**Source paths:** `lessons/067-error-values/main.go`. Paths are relative to the repository root. Keep each example self-contained.

**Working directory:** The repository root (or the root of a disposable replay copy).

**Baseline replay — requires the listed sources:**

```sh
GOTOOLCHAIN=local go run ./lessons/067-error-values/main.go
```

**Baseline prediction:** A function accepts nonnegative n and returns n,nil; for input 2 the caller checks err and prints `2\n`, exit 0.

**Controlled changed case:** Change only input to -2; return errors.New("negative input") with zero value; caller takes the error branch and prints `negative input\n`, exit 0.

**Changed-case replay:** Repeat the exact baseline command(s) above in the disposable copy after the controlled edit. Source edits and deliberate failures belong only in disposable copies, not the unchanged baseline. Capture each command’s exit status directly; do not hide failures with a successful pipeline or a later command.

**Explanation to establish:** The built-in error interface requires Error() string. An error value is not an exception; the caller decides its branch. Explain nil success and the typed-nil boundary without manufacturing a typed-nil error here. Convenience statements are pedagogical inferences from the rule, not assertions about historical design motives.

**Documentation:** Spec: Errors; Interface types. Library: errors.New; $GOROOT/src/errors/errors.go. See the [reference guide](../.context/README.md) for installed documentation and source locations. Language guarantees, library contracts, installed implementation details, and single-run observations are different evidence.

**Verification:** Read the complete example and explain its behavior. Run the baseline and controlled variation from the stated working directory; compare exact stdout, stderr, and exit status with the predictions. For an expected failure, confirm the specified compile, runtime, blocking, or race cause rather than accepting any nonzero exit. Apply source changes only in a disposable copy, then rerun the unchanged baseline. Optional exercises can be explored independently; predictions are not substitutes for observed results.
