# 087 · Read the library’s underlying-slice constraint

**Status:** Specification. Replay requires the listed source files.

**Learning outcome:** Explain the separate roles of S ~[]E and E comparable in a slice constraint.

**Prerequisites:** [057 · Distinguish a type definition from an alias](057-defined-type-alias.md); [084 · Generalize an understood equality search](084-generic-search.md); [085 · Check what a constraint permits](085-constraint-permission.md); [086 · Compare first-match search with slices.Index](086-library-search.md)

**Bounded scope:** No union-constraint survey. Explore additional concepts separately.

**Source paths:** `lessons/087-underlying-slice-constraint/main.go`, `lessons/087-underlying-slice-constraint/main_test.go`. Paths are relative to the repository root. Keep each example self-contained.

**Working directory:** The repository root (or the root of a disposable replay copy).

**Baseline replay — requires the listed sources:**

```sh
GOTOOLCHAIN=local go test -v -count=1 -timeout=10s -run '^TestDefinedSlice$' ./lessons/087-underlying-slice-constraint
```

**Baseline prediction:** Use a minimal forwarding Index[S ~[]E,E comparable] wrapper around slices.Index and a defined Numbers slice. Search [4,7,4] for 4: test gets 0, pass, exit 0.

**Controlled changed case:** Remove only ~ from the S constraint: compile failure, nonzero exit for the defined Numbers argument because its type is distinct from []int.

**Changed-case replay:** Repeat the exact baseline command(s) above in the disposable copy after the controlled edit. Source edits and deliberate failures belong only in disposable copies, not the unchanged baseline. Capture each command’s exit status directly; do not hide failures with a successful pipeline or a later command.

**Explanation to establish:** S describes permitted slice types by their underlying form; E permits element equality. Read these restrictions separately. The wrapper is a signature probe, not a new preferred search implementation. Convenience statements are pedagogical inferences from the rule, not assertions about historical design motives.

**Documentation:** Spec: General interfaces; Underlying types; Type constraints. Library: slices.Index. See the [reference guide](../.context/README.md) for installed documentation and source locations. Language guarantees, library contracts, installed implementation details, and single-run observations are different evidence.

**Verification:** Read the complete example and explain its behavior. Run the baseline and controlled variation from the stated working directory; compare exact stdout, stderr, and exit status with the predictions. For an expected failure, confirm the specified compile, runtime, blocking, or race cause rather than accepting any nonzero exit. Apply source changes only in a disposable copy, then rerun the unchanged baseline. Optional exercises can be explored independently; predictions are not substitutes for observed results. Confirm the named test/example/benchmark actually ran; a no-tests-matched exit 0 is not success.
