# 015 · Locate a binding’s lexical scope

**Status:** Specification. Replay requires the listed source files.

**Learning outcome:** Predict where a declared name can be used.

**Prerequisites:** [013 · Separate a copied value from its original binding](013-assign-copied-value.md); [014 · Distinguish short declaration from assignment](014-short-declarations.md)

**Bounded scope:** Introduce only a plain nested block. Explore additional concepts separately.

**Source paths:** `lessons/015-lexical-scope/main.go`. Paths are relative to the repository root. Keep each example self-contained.

**Working directory:** The repository root (or the root of a disposable replay copy).

**Baseline replay — requires the listed sources:**

```sh
GOTOOLCHAIN=local go run ./lessons/015-lexical-scope/main.go
```

**Baseline prediction:** Inside a plain block `{ ... }`, declare `inner := 2` and print it: `2\n`, exit 0.

**Controlled changed case:** Move only the print after the block: compile failure, nonzero exit; inner is not in scope there (the now-unused declaration may also be diagnosed).

**Changed-case replay:** Repeat the exact baseline command(s) above in the disposable copy after the controlled edit. Source edits and deliberate failures belong only in disposable copies, not the unchanged baseline. Capture each command’s exit status directly; do not hide failures with a successful pipeline or a later command.

**Explanation to establish:** Blocks delimit lexical visibility even without branching or looping. Scope is not a claim about storage lifetime. Convenience statements are pedagogical inferences from the rule, not assertions about historical design motives.

**Documentation:** Spec: Blocks; Declarations and scope. See the [reference guide](../.context/README.md) for installed documentation and source locations. Language guarantees, library contracts, installed implementation details, and single-run observations are different evidence.

**Verification:** Read the complete example and explain its behavior. Run the baseline and controlled variation from the stated working directory; compare exact stdout, stderr, and exit status with the predictions. For an expected failure, confirm the specified compile, runtime, blocking, or race cause rather than accepting any nonzero exit. Apply source changes only in a disposable copy, then rerun the unchanged baseline. Optional exercises can be explored independently; predictions are not substitutes for observed results.
