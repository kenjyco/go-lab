# 034 · Interpret string range positions

**Status:** Specification. Replay requires the listed source files.

**Learning outcome:** Predict byte offsets and decoded rune values from string range.

**Prerequisites:** [026 · Trace a condition-only bounded loop](026-bounded-loop.md); [027 · Read the three-clause loop form](027-three-clause-loop.md); [028 · Recognize an increment statement](028-increment-statement.md); [033 · Decode one rune and its byte width](033-decode-first-rune.md)

**Bounded scope:** No invalid-input experiment here. Explore additional concepts separately.

**Source paths:** `lessons/034-string-range/main.go`. Paths are relative to the repository root. Keep each example self-contained.

**Working directory:** The repository root (or the root of a disposable replay copy).

**Baseline replay — requires the listed sources:**

```sh
GOTOOLCHAIN=local go run ./lessons/034-string-range/main.go
```

**Baseline prediction:** Range over "éA"; print index and numeric rune per iteration: `0 233\n2 65\n`, exit 0.

**Controlled changed case:** Change only the string to "Aé": `0 65\n1 233\n`, exit 0.

**Changed-case replay:** Repeat the exact baseline command(s) above in the disposable copy after the controlled edit. Source edits and deliberate failures belong only in disposable copies, not the unchanged baseline. Capture each command’s exit status directly; do not hide failures with a successful pipeline or a later command.

**Explanation to establish:** String range reports byte positions and decoded code points. It neither counts bytes as characters nor reports a sequence of rune-number indices. Convenience statements are pedagogical inferences from the rule, not assertions about historical design motives.

**Documentation:** Spec: For statements, range clause. See the [reference guide](../.context/README.md) for installed documentation and source locations. Language guarantees, library contracts, installed implementation details, and single-run observations are different evidence.

**Verification:** Read the complete example and explain its behavior. Run the baseline and controlled variation from the stated working directory; compare exact stdout, stderr, and exit status with the predictions. For an expected failure, confirm the specified compile, runtime, blocking, or race cause rather than accepting any nonzero exit. Apply source changes only in a disposable copy, then rerun the unchanged baseline. Optional exercises can be explored independently; predictions are not substitutes for observed results.
