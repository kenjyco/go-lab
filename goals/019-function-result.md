# 019 · Define a function with an input and result

**Status:** Specification. Replay requires the listed source files.

**Learning outcome:** Trace a named computation from argument to returned result.

**Prerequisites:** [006 · Give a variable an explicit type](006-explicit-variable-types.md); [007 · Observe a literal initializer’s default type](007-default-variable-type.md); [013 · Separate a copied value from its original binding](013-assign-copied-value.md); [015 · Locate a binding’s lexical scope](015-lexical-scope.md)

**Bounded scope:** No recursion, methods, or variable argument counts. Explore additional concepts separately.

**Source paths:** `lessons/019-function-result/main.go`. Paths are relative to the repository root. Keep each example self-contained.

**Working directory:** The repository root (or the root of a disposable replay copy).

**Baseline replay — requires the listed sources:**

```sh
GOTOOLCHAIN=local go run ./lessons/019-function-result/main.go
```

**Baseline prediction:** Define `double(n int) int` returning n+n; print double(2): `4\n`, exit 0.

**Controlled changed case:** Change only the call argument to 5: `10\n`, exit 0.

**Changed-case replay:** Repeat the exact baseline command(s) above in the disposable copy after the controlled edit. Source edits and deliberate failures belong only in disposable copies, not the unchanged baseline. Capture each command’s exit status directly; do not hide failures with a successful pipeline or a later command.

**Explanation to establish:** Read name, parameter, result type, body, and return separately. A function names repeatable computation; the caller receives its result. Convenience statements are pedagogical inferences from the rule, not assertions about historical design motives.

**Documentation:** Spec: Function types; Function declarations; Calls; Return statements. See the [reference guide](../.context/README.md) for installed documentation and source locations. Language guarantees, library contracts, installed implementation details, and single-run observations are different evidence.

**Verification:** Read the complete example and explain its behavior. Run the baseline and controlled variation from the stated working directory; compare exact stdout, stderr, and exit status with the predictions. For an expected failure, confirm the specified compile, runtime, blocking, or race cause rather than accepting any nonzero exit. Apply source changes only in a disposable copy, then rerun the unchanged baseline. Optional exercises can be explored independently; predictions are not substitutes for observed results.
