# 086 · Compare first-match search with slices.Index

**Status:** Specification. Replay requires the listed source files.

**Learning outcome:** Judge the custom search against the standard library on identical cases.

**Prerequisites:** [057 · Distinguish a type definition from an alias](057-defined-type-alias.md); [080 · Assert one repeatable property](080-test-assertion.md); [081 · Express several cases of one property](081-table-cases.md); [082 · Ask vet a concrete format question](082-static-format-check.md); [083 · State and verify a concrete search contract](083-first-match-search.md); [084 · Generalize an understood equality search](084-generic-search.md); [085 · Check what a constraint permits](085-constraint-permission.md)

**Bounded scope:** Behavior comparison; retain the named slice case without yet teaching the full signature. Explore additional concepts separately.

**Source paths:** `lessons/086-library-search/main.go`, `lessons/086-library-search/main_test.go`. Paths are relative to the repository root. Keep each example self-contained.

**Working directory:** The repository root (or the root of a disposable replay copy).

**Baseline replay — requires the listed sources:**

```sh
GOTOOLCHAIN=local go test -v -count=1 -timeout=10s -run '^TestIndexAgreement$' ./lessons/086-library-search
```

**Baseline prediction:** TestIndexAgreement compares both implementations for empty, absent, ordinary, and duplicate inputs, including `type Numbers []int` with [4,7,4]. Both return first index 0 for target 4; all cases pass, exit 0.

**Controlled changed case:** Change only the custom implementation to return the last matching index. The duplicate case now differs, custom 2 versus library 0; test failure, nonzero exit.

**Changed-case replay:** Repeat the exact baseline command(s) above in the disposable copy after the controlled edit. Source edits and deliberate failures belong only in disposable copies, not the unchanged baseline. Capture each command’s exit status directly; do not hide failures with a successful pipeline or a later command.

**Explanation to establish:** The installed slices.Index contract is the baseline. When the custom implementation adds no justified capability, prefer the standard operation and record why. Convenience statements are pedagogical inferences from the rule, not assertions about historical design motives.

**Documentation:** Library: slices.Index; $GOROOT/src/slices/slices.go. See the [reference guide](../.context/README.md) for installed documentation and source locations. Language guarantees, library contracts, installed implementation details, and single-run observations are different evidence.

**Verification:** Read the complete example and explain its behavior. Run the baseline and controlled variation from the stated working directory; compare exact stdout, stderr, and exit status with the predictions. For an expected failure, confirm the specified compile, runtime, blocking, or race cause rather than accepting any nonzero exit. Apply source changes only in a disposable copy, then rerun the unchanged baseline. Optional exercises can be explored independently; predictions are not substitutes for observed results. Confirm the named test/example/benchmark actually ran; a no-tests-matched exit 0 is not success.
