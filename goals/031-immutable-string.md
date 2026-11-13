# 031 · Observe the string mutation boundary

**Status:** Specification. Replay requires the listed source files.

**Learning outcome:** Distinguish reading a string byte from assigning to it.

**Prerequisites:** [013 · Separate a copied value from its original binding](013-assign-copied-value.md); [030 · Observe string length and indexing as bytes](030-string-bytes.md)

**Bounded scope:** A separate immutability boundary; no conversion to mutable byte slices. Explore additional concepts separately.

**Source paths:** `lessons/031-immutable-string/main.go`. Paths are relative to the repository root. Keep each example self-contained.

**Working directory:** The repository root (or the root of a disposable replay copy).

**Baseline replay — requires the listed sources:**

```sh
GOTOOLCHAIN=local go run ./lessons/031-immutable-string/main.go
```

**Baseline prediction:** With s="A", print s[0]: `65\n`, exit 0.

**Controlled changed case:** Insert only `s[0] = 66` before the print: compile failure, nonzero exit because a string element is not assignable.

**Changed-case replay:** Repeat the exact baseline command(s) above in the disposable copy after the controlled edit. Source edits and deliberate failures belong only in disposable copies, not the unchanged baseline. Capture each command’s exit status directly; do not hide failures with a successful pipeline or a later command.

**Explanation to establish:** Strings are immutable byte sequences. Replacing a string variable’s value is different from mutating an element of its current string. Convenience statements are pedagogical inferences from the rule, not assertions about historical design motives.

**Documentation:** Spec: String types; Index expressions; Assignment statements. See the [reference guide](../.context/README.md) for installed documentation and source locations. Language guarantees, library contracts, installed implementation details, and single-run observations are different evidence.

**Verification:** Read the complete example and explain its behavior. Run the baseline and controlled variation from the stated working directory; compare exact stdout, stderr, and exit status with the predictions. For an expected failure, confirm the specified compile, runtime, blocking, or race cause rather than accepting any nonzero exit. Apply source changes only in a disposable copy, then rerun the unchanged baseline. Optional exercises can be explored independently; predictions are not substitutes for observed results.
