# 016 · Distinguish a new inner binding from assignment

**Status:** Specification. Replay requires the listed source files.

**Learning outcome:** Trace two same-named variables before calling the inner one shadowing.

**Prerequisites:** [006 · Give a variable an explicit type](006-explicit-variable-types.md); [007 · Observe a literal initializer’s default type](007-default-variable-type.md); [013 · Separate a copied value from its original binding](013-assign-copied-value.md); [015 · Locate a binding’s lexical scope](015-lexical-scope.md)

**Bounded scope:** One small self-contained observation of the outcome above. Use already-established syntax; stop once this prediction and variation are explained. Explore additional concepts separately.

**Source paths:** `lessons/016-shadowed-bindings/main.go`. Paths are relative to the repository root. Keep each example self-contained.

**Working directory:** The repository root (or the root of a disposable replay copy).

**Baseline replay — requires the listed sources:**

```sh
GOTOOLCHAIN=local go run ./lessons/016-shadowed-bindings/main.go
```

**Baseline prediction:** Outer n is 2; inner `var n = 5`; print inside then outside: `5\n2\n`, exit 0.

**Controlled changed case:** Replace the inner declaration with `n = 5`: `5\n5\n`, exit 0.

**Changed-case replay:** Repeat the exact baseline command(s) above in the disposable copy after the controlled edit. Source edits and deliberate failures belong only in disposable copies, not the unchanged baseline. Capture each command’s exit status directly; do not hide failures with a successful pipeline or a later command.

**Explanation to establish:** The declaration creates a distinct int variable; assignment finds the existing visible binding. Name both bindings explicitly in the explanation. Convenience statements are pedagogical inferences from the rule, not assertions about historical design motives.

**Documentation:** Spec: Declarations and scope; Assignment statements. See the [reference guide](../.context/README.md) for installed documentation and source locations. Language guarantees, library contracts, installed implementation details, and single-run observations are different evidence.

**Verification:** Read the complete example and explain its behavior. Run the baseline and controlled variation from the stated working directory; compare exact stdout, stderr, and exit status with the predictions. For an expected failure, confirm the specified compile, runtime, blocking, or race cause rather than accepting any nonzero exit. Apply source changes only in a disposable copy, then rerun the unchanged baseline. Optional exercises can be explored independently; predictions are not substitutes for observed results.
