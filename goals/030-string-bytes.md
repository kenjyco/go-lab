# 030 · Observe string length and indexing as bytes

**Status:** Specification. Replay requires the listed source files.

**Learning outcome:** Predict the byte length and first indexed byte of a string.

**Prerequisites:** [003 · Combine string literals](003-concatenate-strings.md); [004 · Observe a boolean comparison](004-compare-values.md); [005 · Distinguish integer and floating division](005-divide-literals.md); [006 · Give a variable an explicit type](006-explicit-variable-types.md); [007 · Observe a literal initializer’s default type](007-default-variable-type.md); [026 · Trace a condition-only bounded loop](026-bounded-loop.md); [027 · Read the three-clause loop form](027-three-clause-loop.md); [028 · Recognize an increment statement](028-increment-statement.md)

**Bounded scope:** No decoding or rune iteration yet. Explore additional concepts separately.

**Source paths:** `lessons/030-string-bytes/main.go`. Paths are relative to the repository root. Keep each example self-contained.

**Working directory:** The repository root (or the root of a disposable replay copy).

**Baseline replay — requires the listed sources:**

```sh
GOTOOLCHAIN=local go run ./lessons/030-string-bytes/main.go
```

**Baseline prediction:** For s="A", print len(s), s[0]: `1 65\n`, exit 0.

**Controlled changed case:** Change only the string to "é": `2 195\n`, exit 0.

**Changed-case replay:** Repeat the exact baseline command(s) above in the disposable copy after the controlled edit. Source edits and deliberate failures belong only in disposable copies, not the unchanged baseline. Capture each command’s exit status directly; do not hide failures with a successful pipeline or a later command.

**Explanation to establish:** A string is a byte sequence; len counts bytes and indexing yields a byte. The first byte of a UTF-8 encoding need not be a whole character. Stay within bounds. Convenience statements are pedagogical inferences from the rule, not assertions about historical design motives.

**Documentation:** Spec: String types; Index expressions; Length and capacity. See the [reference guide](../.context/README.md) for installed documentation and source locations. Language guarantees, library contracts, installed implementation details, and single-run observations are different evidence.

**Verification:** Read the complete example and explain its behavior. Run the baseline and controlled variation from the stated working directory; compare exact stdout, stderr, and exit status with the predictions. For an expected failure, confirm the specified compile, runtime, blocking, or race cause rather than accepting any nonzero exit. Apply source changes only in a disposable copy, then rerun the unchanged baseline. Optional exercises can be explored independently; predictions are not substitutes for observed results.
