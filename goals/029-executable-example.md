# 029 · Preserve a result with an executable example

**Status:** Specification. Replay requires the listed source files.

**Learning outcome:** Explain how an output expectation detects a changed computation.

**Prerequisites:** [019 · Define a function with an input and result](019-function-result.md); [025 · Choose a branch with a boolean condition](025-boolean-branch.md); [026 · Trace a condition-only bounded loop](026-bounded-loop.md); [027 · Read the three-clause loop form](027-three-clause-loop.md); [028 · Recognize an increment statement](028-increment-statement.md)

**Bounded scope:** The second file and Example/Output convention are supplied harness scaffolding. Defer *testing.T until Goal 080. Explore additional concepts separately.

**Source paths:** `lessons/029-executable-example/main.go`, `lessons/029-executable-example/main_test.go`. Paths are relative to the repository root. Keep each example self-contained.

**Working directory:** The repository root (or the root of a disposable replay copy).

**Baseline replay — requires the listed sources:**

```sh
GOTOOLCHAIN=local go test -v -count=1 -timeout=5s -run '^Example$' ./lessons/029-executable-example/main.go ./lessons/029-executable-example/main_test.go
```

**Baseline prediction:** main.go contains the familiar double function. main_test.go supplies func Example() printing double(2) with `// Output: 4`. The named example passes; exit 0.

**Controlled changed case:** Change only double’s implementation to return n+1; retain the expectation 4. The example fails with got 3, want 4; nonzero exit.

**Changed-case replay:** Repeat the exact baseline command(s) above in the disposable copy after the controlled edit. Source edits and deliberate failures belong only in disposable copies, not the unchanged baseline. Capture each command’s exit status directly; do not hide failures with a successful pipeline or a later command.

**Explanation to establish:** Explicit filenames select two files in the same package; the test harness invokes the example and compares output. -count=1 prevents a cached result from replacing replay. Convenience statements are pedagogical inferences from the rule, not assertions about historical design motives.

**Documentation:** Tool: go help test; go help testfunc; go help packages. Library: testing examples. See the [reference guide](../.context/README.md) for installed documentation and source locations. Language guarantees, library contracts, installed implementation details, and single-run observations are different evidence.

**Verification:** Read the complete example and explain its behavior. Run the baseline and controlled variation from the stated working directory; compare exact stdout, stderr, and exit status with the predictions. For an expected failure, confirm the specified compile, runtime, blocking, or race cause rather than accepting any nonzero exit. Apply source changes only in a disposable copy, then rerun the unchanged baseline. Optional exercises can be explored independently; predictions are not substitutes for observed results. Confirm the named test/example/benchmark actually ran; a no-tests-matched exit 0 is not success.
