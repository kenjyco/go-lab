# 070 · Preserve error identity through context

**Status:** Specification. Replay requires the listed source files.

**Learning outcome:** Distinguish error wrapping from textual formatting.

**Prerequisites:** [067 · Represent failure with an error value](067-error-values.md); [068 · Read a library’s value-and-error contract](068-parse-library-error.md); [069 · Interpret Println’s result values after errors](069-printing-results.md)

**Bounded scope:** Only the necessary format verbs; no error trees or custom Is methods. Explore additional concepts separately.

**Source paths:** `lessons/070-wrapped-error/main.go`. Paths are relative to the repository root. Keep each example self-contained.

**Working directory:** The repository root (or the root of a disposable replay copy).

**Baseline replay — requires the listed sources:**

```sh
GOTOOLCHAIN=local go run ./lessons/070-wrapped-error/main.go
```

**Baseline prediction:** Wrap a sentinel using fmt.Errorf("read: %w", sentinel); print wrapped==sentinel,errors.Is(wrapped,sentinel): `false true\n`, exit 0.

**Controlled changed case:** Change only %w to %v: `false false\n`, exit 0.

**Changed-case replay:** Repeat the exact baseline command(s) above in the disposable copy after the controlled edit. Source edits and deliberate failures belong only in disposable copies, not the unchanged baseline. Capture each command’s exit status directly; do not hide failures with a successful pipeline or a later command.

**Explanation to establish:** Wrapping preserves an inspectable relationship; formatting text alone does not. Use identity inspection, not error-message equality, to identify a failure. Convenience statements are pedagogical inferences from the rule, not assertions about historical design motives.

**Documentation:** Library: fmt.Errorf; errors.Is; $GOROOT/src/errors/wrap.go. See the [reference guide](../.context/README.md) for installed documentation and source locations. Language guarantees, library contracts, installed implementation details, and single-run observations are different evidence.

**Verification:** Read the complete example and explain its behavior. Run the baseline and controlled variation from the stated working directory; compare exact stdout, stderr, and exit status with the predictions. For an expected failure, confirm the specified compile, runtime, blocking, or race cause rather than accepting any nonzero exit. Apply source changes only in a disposable copy, then rerun the unchanged baseline. Optional exercises can be explored independently; predictions are not substitutes for observed results.
