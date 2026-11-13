# 006 · Give a variable an explicit type

**Status:** Specification. Replay requires the listed source files.

**Learning outcome:** Explain why a declared type accepts one initializer and rejects another.

**Prerequisites:** [002 · Give a value a name](002-name-value.md); [003 · Combine string literals](003-concatenate-strings.md); [004 · Observe a boolean comparison](004-compare-values.md); [005 · Distinguish integer and floating division](005-divide-literals.md)

**Bounded scope:** One compatibility question. Classify diagnostics by reason, not exact compiler wording. Explore additional concepts separately.

**Source paths:** `lessons/006-explicit-variable-types/main.go`. Paths are relative to the repository root. Keep each example self-contained.

**Working directory:** The repository root (or the root of a disposable replay copy).

**Baseline replay — requires the listed sources:**

```sh
GOTOOLCHAIN=local go run ./lessons/006-explicit-variable-types/main.go
```

**Baseline prediction:** Declare `var n int8 = 2` and print n: `2\n`, exit 0.

**Controlled changed case:** Change only the declared type int8 to bool: compile failure, nonzero command exit, no program output; integer 2 is not assignable to bool.

**Changed-case replay:** Repeat the exact baseline command(s) above in the disposable copy after the controlled edit. Source edits and deliberate failures belong only in disposable copies, not the unchanged baseline. Capture each command’s exit status directly; do not hide failures with a successful pipeline or a later command.

**Explanation to establish:** The type governs permitted values and operations. Briefly locate the signed integers, unsigned integers, float32/float64, and complex64/complex128 in the spec; this is a type-family reference, not additional experiments. Do not infer implicit mixing of distinct numeric types. Reference names: int8/int16/int32/int64/int; uint8/uint16/uint32/uint64/uint/uintptr; float32/float64; complex64/complex128. Their widths and valid operations come from Numeric types; this table does not teach pointer arithmetic or numeric mixing. Convenience statements are pedagogical inferences from the rule, not assertions about historical design motives.

**Documentation:** Spec: Types; Numeric types; Boolean types; Variable declarations; Assignability. See the [reference guide](../.context/README.md) for installed documentation and source locations. Language guarantees, library contracts, installed implementation details, and single-run observations are different evidence.

**Verification:** Read the complete example and explain its behavior. Run the baseline and controlled variation from the stated working directory; compare exact stdout, stderr, and exit status with the predictions. For an expected failure, confirm the specified compile, runtime, blocking, or race cause rather than accepting any nonzero exit. Apply source changes only in a disposable copy, then rerun the unchanged baseline. Optional exercises can be explored independently; predictions are not substitutes for observed results.
