# 011 · Request another numeric type explicitly

**Status:** Specification. Replay requires the listed source files.

**Learning outcome:** Explain how an explicit conversion resolves the preceding typed-constant mismatch.

**Prerequisites:** [010 · Retain a constant’s explicit type](010-typed-constants.md)

**Bounded scope:** One value-preserving conversion only. Explore additional concepts separately.

**Source paths:** `lessons/011-explicit-conversion/main.go`. Paths are relative to the repository root. Keep each example self-contained.

**Working directory:** The repository root (or the root of a disposable replay copy).

**Baseline replay — requires the listed sources:**

```sh
GOTOOLCHAIN=local go run ./lessons/011-explicit-conversion/main.go
```

**Baseline prediction:** With `const k int8 = 2`, initialize `var n int64 = int64(k)` and print n: `2\n`, exit 0.

**Controlled changed case:** Remove only `int64(...)`, assigning k directly: compile failure, nonzero exit for incompatible typed assignment.

**Changed-case replay:** Repeat the exact baseline command(s) above in the disposable copy after the controlled edit. Source edits and deliberate failures belong only in disposable copies, not the unchanged baseline. Capture each command’s exit status directly; do not hide failures with a successful pipeline or a later command.

**Explanation to establish:** The conversion explicitly requests int64. Similar parentheses do not make it a function call. Value-changing conversions and other conversion failures remain deferred follow-ups. Convenience statements are pedagogical inferences from the rule, not assertions about historical design motives.

**Documentation:** Spec: Conversions; Constant expressions. See the [reference guide](../.context/README.md) for installed documentation and source locations. Language guarantees, library contracts, installed implementation details, and single-run observations are different evidence.

**Verification:** Read the complete example and explain its behavior. Run the baseline and controlled variation from the stated working directory; compare exact stdout, stderr, and exit status with the predictions. For an expected failure, confirm the specified compile, runtime, blocking, or race cause rather than accepting any nonzero exit. Apply source changes only in a disposable copy, then rerun the unchanged baseline. Optional exercises can be explored independently; predictions are not substitutes for observed results.
