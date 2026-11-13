# 010 · Retain a constant’s explicit type

**Status:** Specification. Replay requires the listed source files.

**Learning outcome:** Distinguish a typed constant from the same untyped value.

**Prerequisites:** [009 · Check a constant in its destination type](009-constant-representability.md)

**Bounded scope:** No conversion in this goal. Explore additional concepts separately.

**Source paths:** `lessons/010-typed-constants/main.go`. Paths are relative to the repository root. Keep each example self-contained.

**Working directory:** The repository root (or the root of a disposable replay copy).

**Baseline replay — requires the listed sources:**

```sh
GOTOOLCHAIN=local go run ./lessons/010-typed-constants/main.go
```

**Baseline prediction:** Use `const k = 2; var n int64 = k` and print n: `2\n`, exit 0.

**Controlled changed case:** Change only the declaration to `const k int8 = 2`: compile failure, nonzero exit; the typed constant is not assignable directly to int64.

**Changed-case replay:** Repeat the exact baseline command(s) above in the disposable copy after the controlled edit. Source edits and deliberate failures belong only in disposable copies, not the unchanged baseline. Capture each command’s exit status directly; do not hide failures with a successful pipeline or a later command.

**Explanation to establish:** Explicitly typing a constant retains that type even when the numeric value fits another type. Convenience statements are pedagogical inferences from the rule, not assertions about historical design motives.

**Documentation:** Spec: Constant declarations; Assignability. See the [reference guide](../.context/README.md) for installed documentation and source locations. Language guarantees, library contracts, installed implementation details, and single-run observations are different evidence.

**Verification:** Read the complete example and explain its behavior. Run the baseline and controlled variation from the stated working directory; compare exact stdout, stderr, and exit status with the predictions. For an expected failure, confirm the specified compile, runtime, blocking, or race cause rather than accepting any nonzero exit. Apply source changes only in a disposable copy, then rerun the unchanged baseline. Optional exercises can be explored independently; predictions are not substitutes for observed results.
