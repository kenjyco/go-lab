# 013 · Separate a copied value from its original binding

**Status:** Specification. Replay requires the listed source files.

**Learning outcome:** Predict why assigning a scalar does not keep two variables connected.

**Prerequisites:** [002 · Give a value a name](002-name-value.md); [006 · Give a variable an explicit type](006-explicit-variable-types.md); [007 · Observe a literal initializer’s default type](007-default-variable-type.md); [012 · Predict zero values](012-zero-values.md)

**Bounded scope:** No reference-containing values. Explore additional concepts separately.

**Source paths:** `lessons/013-assign-copied-value/main.go`. Paths are relative to the repository root. Keep each example self-contained.

**Working directory:** The repository root (or the root of a disposable replay copy).

**Baseline replay — requires the listed sources:**

```sh
GOTOOLCHAIN=local go run ./lessons/013-assign-copied-value/main.go
```

**Baseline prediction:** Use `var a = 2; var b = a; a = 5`; print a and b: `5 2\n`, exit 0.

**Controlled changed case:** Change only the assignment to `a = 9`: `9 2\n`, exit 0.

**Changed-case replay:** Repeat the exact baseline command(s) above in the disposable copy after the controlled edit. Source edits and deliberate failures belong only in disposable copies, not the unchanged baseline. Capture each command’s exit status directly; do not hide failures with a successful pipeline or a later command.

**Explanation to establish:** Initialization gave b a value; later assignment replaces only a’s stored value. Revisit Goal 002’s initializer to distinguish changing source initialization from reassigning after b already exists. Convenience statements are pedagogical inferences from the rule, not assertions about historical design motives.

**Documentation:** Spec: Assignment statements; Variable declarations. See the [reference guide](../.context/README.md) for installed documentation and source locations. Language guarantees, library contracts, installed implementation details, and single-run observations are different evidence.

**Verification:** Read the complete example and explain its behavior. Run the baseline and controlled variation from the stated working directory; compare exact stdout, stderr, and exit status with the predictions. For an expected failure, confirm the specified compile, runtime, blocking, or race cause rather than accepting any nonzero exit. Apply source changes only in a disposable copy, then rerun the unchanged baseline. Optional exercises can be explored independently; predictions are not substitutes for observed results.
