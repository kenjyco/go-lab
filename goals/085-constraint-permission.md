# 085 · Check what a constraint permits

**Status:** Specification. Replay requires the listed source files.

**Learning outcome:** Predict whether the generic implementation may compare two parameter values.

**Prerequisites:** [084 · Generalize an understood equality search](084-generic-search.md)

**Bounded scope:** Retain the interface-value caveat as a boundary, not an unplanned third experiment. Explore additional concepts separately.

**Source paths:** `lessons/085-constraint-permission/main.go`, `lessons/085-constraint-permission/main_test.go`. Paths are relative to the repository root. Keep each example self-contained.

**Working directory:** The repository root (or the root of a disposable replay copy).

**Baseline replay — requires the listed sources:**

```sh
GOTOOLCHAIN=local go test -v -count=1 -timeout=10s -run '^TestConstraint$' ./lessons/085-constraint-permission
```

**Baseline prediction:** With T comparable, the already-known generic Index and integer/string tests compile and pass, exit 0.

**Controlled changed case:** Change only the constraint comparable to any: compile failure, nonzero exit at the equality operation; the implementation may not compare arbitrary T values.

**Changed-case replay:** Repeat the exact baseline command(s) above in the disposable copy after the controlled edit. Source edits and deliberate failures belong only in disposable copies, not the unchanged baseline. Capture each command’s exit status directly; do not hide failures with a successful pipeline or a later command.

**Explanation to establish:** The constraint authorizes equality in the generic body. Before any future interface-element use, explain the caveat: an interface holding a non-comparable dynamic value can still cause a runtime comparison panic; comparable is not a universal runtime no-panic guarantee. Convenience statements are pedagogical inferences from the rule, not assertions about historical design motives.

**Documentation:** Spec: Type constraints; Satisfying a type constraint; Comparison operators. See the [reference guide](../.context/README.md) for installed documentation and source locations. Language guarantees, library contracts, installed implementation details, and single-run observations are different evidence.

**Verification:** Read the complete example and explain its behavior. Run the baseline and controlled variation from the stated working directory; compare exact stdout, stderr, and exit status with the predictions. For an expected failure, confirm the specified compile, runtime, blocking, or race cause rather than accepting any nonzero exit. Apply source changes only in a disposable copy, then rerun the unchanged baseline. Optional exercises can be explored independently; predictions are not substitutes for observed results. Confirm the named test/example/benchmark actually ran; a no-tests-matched exit 0 is not success.
