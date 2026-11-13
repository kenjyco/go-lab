# 033 · Decode one rune and its byte width

**Status:** Specification. Replay requires the listed source files.

**Learning outcome:** Interpret the two results of explicit UTF-8 decoding.

**Prerequisites:** [021 · Receive multiple result positions](021-multiple-results.md); [022 · Evaluate values before assigning multiple destinations](022-tuple-assignment.md); [023 · Mix existing and new names in a short declaration](023-mixed-short-declaration.md); [024 · Discard a result explicitly](024-discard-result.md); [026 · Trace a condition-only bounded loop](026-bounded-loop.md); [027 · Read the three-clause loop form](027-three-clause-loop.md); [028 · Recognize an increment statement](028-increment-statement.md); [032 · Distinguish byte and rune counts](032-byte-rune-counts.md)

**Bounded scope:** No range syntax yet. Explore additional concepts separately.

**Source paths:** `lessons/033-decode-first-rune/main.go`. Paths are relative to the repository root. Keep each example self-contained.

**Working directory:** The repository root (or the root of a disposable replay copy).

**Baseline replay — requires the listed sources:**

```sh
GOTOOLCHAIN=local go run ./lessons/033-decode-first-rune/main.go
```

**Baseline prediction:** Print the numeric rune and width from utf8.DecodeRuneInString("éA"): `233 2\n`, exit 0.

**Controlled changed case:** Change only the string to "Aé": `65 1\n`, exit 0.

**Changed-case replay:** Repeat the exact baseline command(s) above in the disposable copy after the controlled edit. Source edits and deliberate failures belong only in disposable copies, not the unchanged baseline. Capture each command’s exit status directly; do not hide failures with a successful pipeline or a later command.

**Explanation to establish:** Decoding returns a code point and the number of bytes consumed. Read the documented RuneError/width behavior for invalid and empty input as a boundary; do not assume all strings are valid text. Convenience statements are pedagogical inferences from the rule, not assertions about historical design motives.

**Documentation:** Library: unicode/utf8.DecodeRuneInString; $GOROOT/src/unicode/utf8/utf8.go. See the [reference guide](../.context/README.md) for installed documentation and source locations. Language guarantees, library contracts, installed implementation details, and single-run observations are different evidence.

**Verification:** Read the complete example and explain its behavior. Run the baseline and controlled variation from the stated working directory; compare exact stdout, stderr, and exit status with the predictions. For an expected failure, confirm the specified compile, runtime, blocking, or race cause rather than accepting any nonzero exit. Apply source changes only in a disposable copy, then rerun the unchanged baseline. Optional exercises can be explored independently; predictions are not substitutes for observed results.
