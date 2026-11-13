# 083 · State and verify a concrete search contract

**Status:** Specification. Replay requires the listed source files.

**Learning outcome:** Predict the earliest matching index or the absence sentinel.

**Prerequisites:** [025 · Choose a branch with a boolean condition](025-boolean-branch.md); [026 · Trace a condition-only bounded loop](026-bounded-loop.md); [027 · Read the three-clause loop form](027-three-clause-loop.md); [028 · Recognize an increment statement](028-increment-statement.md); [039 · Copy a slice descriptor independently](039-slice-descriptor-copy.md); [040 · Observe shared elements through copied slices](040-slice-shared-elements.md); [080 · Assert one repeatable property](080-test-assertion.md); [081 · Express several cases of one property](081-table-cases.md); [082 · Ask vet a concrete format question](082-static-format-check.md)

**Bounded scope:** No sorting, index structure, optimization, or early generic abstraction. Explore additional concepts separately.

**Source paths:** `lessons/083-first-match-search/main.go`, `lessons/083-first-match-search/main_test.go`. Paths are relative to the repository root. Keep each example self-contained.

**Working directory:** The repository root (or the root of a disposable replay copy).

**Baseline replay — requires the listed sources:**

```sh
GOTOOLCHAIN=local go test -v -count=1 -timeout=10s -run '^TestFirstMatch$' ./lessons/083-first-match-search
```

**Baseline prediction:** Implement integer first-match search. A focused probe over [4,7,4] for target 4 returns 0. TestFirstMatch also preserves empty, absent, and duplicate cases; pass, exit 0.

**Controlled changed case:** Change only the probe’s target to 8; its required result is -1. Update only that probe’s paired expected value from 0 to -1; retain the fixed edge-case table. All cases pass, exit 0.

**Changed-case replay:** Repeat the exact baseline command(s) above in the disposable copy after the controlled edit. Source edits and deliberate failures belong only in disposable copies, not the unchanged baseline. Capture each command’s exit status directly; do not hide failures with a successful pipeline or a later command.

**Explanation to establish:** The invariant is that no earlier examined element matched; return the first matching index, otherwise -1. Establish this concrete operation before introducing a type parameter. Convenience statements are pedagogical inferences from the rule, not assertions about historical design motives.

**Documentation:** Spec: For statements; Comparison operators; Return statements. See the [reference guide](../.context/README.md) for installed documentation and source locations. Language guarantees, library contracts, installed implementation details, and single-run observations are different evidence.

**Verification:** Read the complete example and explain its behavior. Run the baseline and controlled variation from the stated working directory; compare exact stdout, stderr, and exit status with the predictions. For an expected failure, confirm the specified compile, runtime, blocking, or race cause rather than accepting any nonzero exit. Apply source changes only in a disposable copy, then rerun the unchanged baseline. Optional exercises can be explored independently; predictions are not substitutes for observed results. Confirm the named test/example/benchmark actually ran; a no-tests-matched exit 0 is not success.
