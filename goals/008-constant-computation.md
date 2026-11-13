# 008 · Separate constants from stored variables

**Status:** Specification. Replay requires the listed source files.

**Learning outcome:** Distinguish exact constant computation from a runtime variable’s representation.

**Prerequisites:** [003 · Combine string literals](003-concatenate-strings.md); [004 · Observe a boolean comparison](004-compare-values.md); [005 · Distinguish integer and floating division](005-divide-literals.md); [006 · Give a variable an explicit type](006-explicit-variable-types.md); [007 · Observe a literal initializer’s default type](007-default-variable-type.md)

**Bounded scope:** One small self-contained observation of the outcome above. Use already-established syntax; stop once this prediction and variation are explained. Explore additional concepts separately.

**Source paths:** `lessons/008-constant-computation/main.go`. Paths are relative to the repository root. Keep each example self-contained.

**Working directory:** The repository root (or the root of a disposable replay copy).

**Baseline replay — requires the listed sources:**

```sh
GOTOOLCHAIN=local go run ./lessons/008-constant-computation/main.go
```

**Baseline prediction:** Declare `const k = 100000000000000000000`; print `k-k+1`: `1\n`, exit 0.

**Controlled changed case:** Replace const with var, leaving the initializer and expression unchanged: compile failure, nonzero exit, because the default int cannot represent the initializer.

**Changed-case replay:** Repeat the exact baseline command(s) above in the disposable copy after the controlled edit. Source edits and deliberate failures belong only in disposable copies, not the unchanged baseline. Capture each command’s exit status directly; do not hide failures with a successful pipeline or a later command.

**Explanation to establish:** Untyped numeric constants permit exact computation before a storage type is needed. This supports expressing values without choosing a machine representation prematurely; it promises neither unlimited runtime integers nor unlimited compiler resources. Convenience statements are pedagogical inferences from the rule, not assertions about historical design motives.

**Documentation:** Spec: Constants; Representability; Variable declarations. See the [reference guide](../.context/README.md) for installed documentation and source locations. Language guarantees, library contracts, installed implementation details, and single-run observations are different evidence.

**Verification:** Read the complete example and explain its behavior. Run the baseline and controlled variation from the stated working directory; compare exact stdout, stderr, and exit status with the predictions. For an expected failure, confirm the specified compile, runtime, blocking, or race cause rather than accepting any nonzero exit. Apply source changes only in a disposable copy, then rerun the unchanged baseline. Optional exercises can be explored independently; predictions are not substitutes for observed results.
