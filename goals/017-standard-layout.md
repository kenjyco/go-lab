# 017 · Observe standardized source layout

**Status:** Specification. Replay requires the listed source files.

**Learning outcome:** Predict that gofmt normalizes spacing without changing this program’s result.

**Prerequisites:** [015 · Locate a binding’s lexical scope](015-lexical-scope.md); [016 · Distinguish a new inner binding from assignment](016-shadowed-bindings.md)

**Bounded scope:** Do not combine this with the newline parsing failure; that has its own goal. Explore additional concepts separately.

**Source paths:** `lessons/017-standard-layout/main.go`. Paths are relative to the repository root. Keep each example self-contained.

**Working directory:** The repository root (or the root of a disposable replay copy).

**Baseline replay — requires the listed sources:**

```sh
gofmt ./lessons/017-standard-layout/main.go
GOTOOLCHAIN=local go run ./lessons/017-standard-layout/main.go
```

**Baseline prediction:** Use a valid awkwardly spaced file that prints 5. gofmt writes canonical source to stdout, exits 0, and leaves the original file unchanged. The run prints `5\n`, exit 0.

**Controlled changed case:** Change only spacing on existing lines without moving tokens across newlines. gofmt produces byte-identical canonical text; both runs still print `5\n`, exit 0.

**Changed-case replay:** Repeat the exact baseline command(s) above in the disposable copy after the controlled edit. Source edits and deliberate failures belong only in disposable copies, not the unchanged baseline. Capture each command’s exit status directly; do not hide failures with a successful pipeline or a later command.

**Explanation to establish:** gofmt answers a layout question. Formatting output is source text, not program output; use no -w for this observation. Convenience statements are pedagogical inferences from the rule, not assertions about historical design motives.

**Documentation:** Tool: gofmt -h. Spec: Source code representation; Semicolons. See the [reference guide](../.context/README.md) for installed documentation and source locations. Language guarantees, library contracts, installed implementation details, and single-run observations are different evidence.

**Verification:** Read the complete example and explain its behavior. Run the baseline and controlled variation from the stated working directory; compare exact stdout, stderr, and exit status with the predictions. For an expected failure, confirm the specified compile, runtime, blocking, or race cause rather than accepting any nonzero exit. Apply source changes only in a disposable copy, then rerun the unchanged baseline. Optional exercises can be explored independently; predictions are not substitutes for observed results.
