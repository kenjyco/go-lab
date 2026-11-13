# 032 · Distinguish byte and rune counts

**Status:** Specification. Replay requires the listed source files.

**Learning outcome:** Predict when byte and rune counts differ for UTF-8 text.

**Prerequisites:** [030 · Observe string length and indexing as bytes](030-string-bytes.md); [031 · Observe the string mutation boundary](031-immutable-string.md)

**Bounded scope:** No grapheme algorithm; use local source for aliases if a builtin alias lookup is unavailable through go doc. Explore additional concepts separately.

**Source paths:** `lessons/032-byte-rune-counts/main.go`. Paths are relative to the repository root. Keep each example self-contained.

**Working directory:** The repository root (or the root of a disposable replay copy).

**Baseline replay — requires the listed sources:**

```sh
GOTOOLCHAIN=local go run ./lessons/032-byte-rune-counts/main.go
```

**Baseline prediction:** Print len(s), utf8.RuneCountInString(s) for "go": `2 2\n`, exit 0.

**Controlled changed case:** Change only s to "é": `2 1\n`, exit 0.

**Changed-case replay:** Repeat the exact baseline command(s) above in the disposable copy after the controlled edit. Source edits and deliberate failures belong only in disposable copies, not the unchanged baseline. Capture each command’s exit status directly; do not hide failures with a successful pipeline or a later command.

**Explanation to establish:** byte is an alias of uint8; rune is an alias of int32. UTF-8 has variable-width encodings. Rune counts are not general counts of user-perceived characters, and arbitrary strings need not be valid UTF-8. Convenience statements are pedagogical inferences from the rule, not assertions about historical design motives.

**Documentation:** Spec: String types; Numeric types. Library: unicode/utf8.RuneCountInString; $GOROOT/src/builtin/builtin.go; $GOROOT/src/unicode/utf8/utf8.go. See the [reference guide](../.context/README.md) for installed documentation and source locations. Language guarantees, library contracts, installed implementation details, and single-run observations are different evidence.

**Verification:** Read the complete example and explain its behavior. Run the baseline and controlled variation from the stated working directory; compare exact stdout, stderr, and exit status with the predictions. For an expected failure, confirm the specified compile, runtime, blocking, or race cause rather than accepting any nonzero exit. Apply source changes only in a disposable copy, then rerun the unchanged baseline. Optional exercises can be explored independently; predictions are not substitutes for observed results.
