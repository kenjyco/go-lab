# 057 · Distinguish a type definition from an alias

**Status:** Specification. Replay requires the listed source files.

**Learning outcome:** Predict assignment compatibility after replacing an alias with a defined type.

**Prerequisites:** [006 · Give a variable an explicit type](006-explicit-variable-types.md); [007 · Observe a literal initializer’s default type](007-default-variable-type.md); [010 · Retain a constant’s explicit type](010-typed-constants.md); [011 · Request another numeric type explicitly](011-explicit-conversion.md); [050 · Copy an integer struct field](050-struct-field-copy.md); [051 · Trace a copied slice field](051-struct-reference-field.md)

**Bounded scope:** One small self-contained observation of the outcome above. Use already-established syntax; stop once this prediction and variation are explained. Explore additional concepts separately.

**Source paths:** `lessons/057-defined-type-alias/main.go`. Paths are relative to the repository root. Keep each example self-contained.

**Working directory:** The repository root (or the root of a disposable replay copy).

**Baseline replay — requires the listed sources:**

```sh
GOTOOLCHAIN=local go run ./lessons/057-defined-type-alias/main.go
```

**Baseline prediction:** Use `type Count = int`, a Count variable c=2, and `var n int = c`; print n: `2\n`, exit 0.

**Controlled changed case:** Remove only = from the type declaration: compile failure, nonzero exit; Count is now a distinct defined type, so this assignment needs explicit conversion.

**Changed-case replay:** Repeat the exact baseline command(s) above in the disposable copy after the controlled edit. Source edits and deliberate failures belong only in disposable copies, not the unchanged baseline. Capture each command’s exit status directly; do not hide failures with a successful pipeline or a later command.

**Explanation to establish:** An alias names an existing type; a definition creates type identity. The previously learned int(c) conversion could resolve this mismatch, but is not an extra changed case. Convenience statements are pedagogical inferences from the rule, not assertions about historical design motives.

**Documentation:** Spec: Type definitions; Alias declarations; Assignability; Conversions. See the [reference guide](../.context/README.md) for installed documentation and source locations. Language guarantees, library contracts, installed implementation details, and single-run observations are different evidence.

**Verification:** Read the complete example and explain its behavior. Run the baseline and controlled variation from the stated working directory; compare exact stdout, stderr, and exit status with the predictions. For an expected failure, confirm the specified compile, runtime, blocking, or race cause rather than accepting any nonzero exit. Apply source changes only in a disposable copy, then rerun the unchanged baseline. Optional exercises can be explored independently; predictions are not substitutes for observed results.
