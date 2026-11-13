# 007 · Observe a literal initializer’s default type

**Status:** Specification. Replay requires the listed source files.

**Learning outcome:** Identify the default type selected for an untyped initializer.

**Prerequisites:** [002 · Give a value a name](002-name-value.md); [003 · Combine string literals](003-concatenate-strings.md); [004 · Observe a boolean comparison](004-compare-values.md); [005 · Distinguish integer and floating division](005-divide-literals.md); [006 · Give a variable an explicit type](006-explicit-variable-types.md)

**Bounded scope:** Do not teach general formatting or variable numeric conversion. Explore additional concepts separately.

**Source paths:** `lessons/007-default-variable-type/main.go`. Paths are relative to the repository root. Keep each example self-contained.

**Working directory:** The repository root (or the root of a disposable replay copy).

**Baseline replay — requires the listed sources:**

```sh
GOTOOLCHAIN=local go run ./lessons/007-default-variable-type/main.go
```

**Baseline prediction:** With `var n = 2`, use the supplied observation `fmt.Printf("%T\n", n)`: `int\n`, exit 0.

**Controlled changed case:** Change only the initializer to `2.5`: `float64\n`, exit 0.

**Changed-case replay:** Repeat the exact baseline command(s) above in the disposable copy after the controlled edit. Source edits and deliberate failures belong only in disposable copies, not the unchanged baseline. Capture each command’s exit status directly; do not hide failures with a successful pipeline or a later command.

**Explanation to establish:** An untyped initializer receives a default type in this variable declaration. Inference chooses a type; it does not leave the variable untyped. The supplied %T verb reports a type and is only observation scaffolding here. Convenience statements are pedagogical inferences from the rule, not assertions about historical design motives.

**Documentation:** Spec: Constants; Variable declarations. Library: fmt formatting, %T. See the [reference guide](../.context/README.md) for installed documentation and source locations. Language guarantees, library contracts, installed implementation details, and single-run observations are different evidence.

**Verification:** Read the complete example and explain its behavior. Run the baseline and controlled variation from the stated working directory; compare exact stdout, stderr, and exit status with the predictions. For an expected failure, confirm the specified compile, runtime, blocking, or race cause rather than accepting any nonzero exit. Apply source changes only in a disposable copy, then rerun the unchanged baseline. Optional exercises can be explored independently; predictions are not substitutes for observed results.
