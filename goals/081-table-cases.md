# 081 · Express several cases of one property

**Status:** Specification. Replay requires the listed source files.

**Learning outcome:** Read a table as several inputs and expected outputs for one operation.

**Prerequisites:** [035 · Copy a fixed-size array](035-array-copy.md); [036 · Check an array index at runtime](036-index-bounds.md); [037 · Observe copied range element values](037-range-element-copy.md); [050 · Copy an integer struct field](050-struct-field-copy.md); [051 · Trace a copied slice field](051-struct-reference-field.md); [080 · Assert one repeatable property](080-test-assertion.md)

**Bounded scope:** No subtest hierarchy, fuzzing, or test helper framework. Explore additional concepts separately.

**Source paths:** `lessons/081-table-cases/main.go`, `lessons/081-table-cases/main_test.go`. Paths are relative to the repository root. Keep each example self-contained.

**Working directory:** The repository root (or the root of a disposable replay copy).

**Baseline replay — requires the listed sources:**

```sh
GOTOOLCHAIN=local go test -v -count=1 -timeout=10s -run '^TestDoubleCases$' ./lessons/081-table-cases
```

**Baseline prediction:** TestDoubleCases iterates a small slice of anonymous structs holding (input,want)=(0,0),(2,4),(5,10). All cases pass, exit 0.

**Controlled changed case:** Change only implementation n+n to n+1, keeping the table fixed: assertions identify mismatches, including 2→3 instead of 4; nonzero exit.

**Changed-case replay:** Repeat the exact baseline command(s) above in the disposable copy after the controlled edit. Source edits and deliberate failures belong only in disposable copies, not the unchanged baseline. Capture each command’s exit status directly; do not hide failures with a successful pipeline or a later command.

**Explanation to establish:** Cases share one known property and give useful failure context. The table is ordinary slice, struct, range, and assertion code rather than new test machinery. Convenience statements are pedagogical inferences from the rule, not assertions about historical design motives.

**Documentation:** Library: testing.T.Errorf. Spec: Composite literals; For statements. See the [reference guide](../.context/README.md) for installed documentation and source locations. Language guarantees, library contracts, installed implementation details, and single-run observations are different evidence.

**Verification:** Read the complete example and explain its behavior. Run the baseline and controlled variation from the stated working directory; compare exact stdout, stderr, and exit status with the predictions. For an expected failure, confirm the specified compile, runtime, blocking, or race cause rather than accepting any nonzero exit. Apply source changes only in a disposable copy, then rerun the unchanged baseline. Optional exercises can be explored independently; predictions are not substitutes for observed results. Confirm the named test/example/benchmark actually ran; a no-tests-matched exit 0 is not success.
