# 064 · Read a variadic function’s slice parameter

**Status:** Specification. Replay requires the listed source files.

**Learning outcome:** Predict how separate arguments become a variadic slice parameter.

**Prerequisites:** [021 · Receive multiple result positions](021-multiple-results.md); [022 · Evaluate values before assigning multiple destinations](022-tuple-assignment.md); [023 · Mix existing and new names in a short declaration](023-mixed-short-declaration.md); [024 · Discard a result explicitly](024-discard-result.md); [026 · Trace a condition-only bounded loop](026-bounded-loop.md); [027 · Read the three-clause loop form](027-three-clause-loop.md); [028 · Recognize an increment statement](028-increment-statement.md); [039 · Copy a slice descriptor independently](039-slice-descriptor-copy.md); [040 · Observe shared elements through copied slices](040-slice-shared-elements.md); [062 · Trace an interface’s dynamic value](062-interface-payload.md)

**Bounded scope:** Do not interpret error values or Println’s result signature here. Explore additional concepts separately.

**Source paths:** `lessons/064-variadic-parameter/main.go`. Paths are relative to the repository root. Keep each example self-contained.

**Working directory:** The repository root (or the root of a disposable replay copy).

**Baseline replay — requires the listed sources:**

```sh
GOTOOLCHAIN=local go run ./lessons/064-variadic-parameter/main.go
```

**Baseline prediction:** Define total(ns ...int) with a bounded range sum; print total(2,3): `5\n`, exit 0.

**Controlled changed case:** Change only the second argument from 3 to 4: `6\n`, exit 0.

**Changed-case replay:** Repeat the exact baseline command(s) above in the disposable copy after the controlled edit. Source edits and deliberate failures belong only in disposable copies, not the unchanged baseline. Capture each command’s exit status directly; do not hide failures with a successful pipeline or a later command.

**Explanation to establish:** The variadic parameter is a slice inside the function. Several int arguments provide its elements; this extends already-known calls and slice iteration. Convenience statements are pedagogical inferences from the rule, not assertions about historical design motives.

**Documentation:** Spec: Function types; Passing arguments to ... parameters. See the [reference guide](../.context/README.md) for installed documentation and source locations. Language guarantees, library contracts, installed implementation details, and single-run observations are different evidence.

**Verification:** Read the complete example and explain its behavior. Run the baseline and controlled variation from the stated working directory; compare exact stdout, stderr, and exit status with the predictions. For an expected failure, confirm the specified compile, runtime, blocking, or race cause rather than accepting any nonzero exit. Apply source changes only in a disposable copy, then rerun the unchanged baseline. Optional exercises can be explored independently; predictions are not substitutes for observed results.
