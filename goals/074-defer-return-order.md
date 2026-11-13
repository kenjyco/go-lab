# 074 · Order cleanup on ordinary returns

**Status:** Specification. Replay requires the listed source files.

**Learning outcome:** Predict deferred calls in reverse registration order, including early return.

**Prerequisites:** [025 · Choose a branch with a boolean condition](025-boolean-branch.md); [073 · Predict when deferred arguments are evaluated](073-deferred-arguments.md)

**Bounded scope:** One cleanup-order rule; no resource API yet. Explore additional concepts separately.

**Source paths:** `lessons/074-defer-return-order/main.go`. Paths are relative to the repository root. Keep each example self-contained.

**Working directory:** The repository root (or the root of a disposable replay copy).

**Baseline replay — requires the listed sources:**

```sh
GOTOOLCHAIN=local go run ./lessons/074-defer-return-order/main.go
```

**Baseline prediction:** Register deferred prints 1 then 2; with early=false, pass an if early return and print 3: `3\n2\n1\n`, exit 0.

**Controlled changed case:** Change only early to true: `2\n1\n`, exit 0.

**Changed-case replay:** Repeat the exact baseline command(s) above in the disposable copy after the controlled edit. Source edits and deliberate failures belong only in disposable copies, not the unchanged baseline. Capture each command’s exit status directly; do not hide failures with a successful pipeline or a later command.

**Explanation to establish:** Both ordinary return paths run deferred calls in last-in-first-out order. Cleanup can be placed next to acquisition, but a long loop can accumulate defers until the surrounding function returns. Convenience statements are pedagogical inferences from the rule, not assertions about historical design motives.

**Documentation:** Spec: Defer statements; Return statements. See the [reference guide](../.context/README.md) for installed documentation and source locations. Language guarantees, library contracts, installed implementation details, and single-run observations are different evidence.

**Verification:** Read the complete example and explain its behavior. Run the baseline and controlled variation from the stated working directory; compare exact stdout, stderr, and exit status with the predictions. For an expected failure, confirm the specified compile, runtime, blocking, or race cause rather than accepting any nonzero exit. Apply source changes only in a disposable copy, then rerun the unchanged baseline. Optional exercises can be explored independently; predictions are not substitutes for observed results.
