# 036 · Check an array index at runtime

**Status:** Specification. Replay requires the listed source files.

**Learning outcome:** Distinguish a valid element index from a runtime bounds failure.

**Prerequisites:** [006 · Give a variable an explicit type](006-explicit-variable-types.md); [007 · Observe a literal initializer’s default type](007-default-variable-type.md); [035 · Copy a fixed-size array](035-array-copy.md)

**Bounded scope:** One bounds failure; no recovery machinery or exact stack trace matching. Explore additional concepts separately.

**Source paths:** `lessons/036-index-bounds/main.go`. Paths are relative to the repository root. Keep each example self-contained.

**Working directory:** The repository root (or the root of a disposable replay copy).

**Baseline replay — requires the listed sources:**

```sh
GOTOOLCHAIN=local go run ./lessons/036-index-bounds/main.go
```

**Baseline prediction:** a is [2]int{2,3}; variable i is 1; print a[i]: `3\n`, exit 0.

**Controlled changed case:** Change only i’s initializer to 2: runtime index-out-of-range panic, nonzero command exit; no successful value line.

**Changed-case replay:** Repeat the exact baseline command(s) above in the disposable copy after the controlled edit. Source edits and deliberate failures belong only in disposable copies, not the unchanged baseline. Capture each command’s exit status directly; do not hide failures with a successful pipeline or a later command.

**Explanation to establish:** Valid indices are from zero through length minus one. Use a variable index so this observation is a runtime check; a constant out-of-range index would instead be rejected at compile time. Convenience statements are pedagogical inferences from the rule, not assertions about historical design motives.

**Documentation:** Spec: Index expressions; Run-time panics. See the [reference guide](../.context/README.md) for installed documentation and source locations. Language guarantees, library contracts, installed implementation details, and single-run observations are different evidence.

**Verification:** Read the complete example and explain its behavior. Run the baseline and controlled variation from the stated working directory; compare exact stdout, stderr, and exit status with the predictions. For an expected failure, confirm the specified compile, runtime, blocking, or race cause rather than accepting any nonzero exit. Apply source changes only in a disposable copy, then rerun the unchanged baseline. Optional exercises can be explored independently; predictions are not substitutes for observed results.
