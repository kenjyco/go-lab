# 068 · Read a library’s value-and-error contract

**Status:** Specification. Replay requires the listed source files.

**Learning outcome:** Apply the established error-checking pattern to strconv.Atoi.

**Prerequisites:** [067 · Represent failure with an error value](067-error-values.md)

**Bounded scope:** No wrapping or errors.As; read the library contract after error introduction. Explore additional concepts separately.

**Source paths:** `lessons/068-parse-library-error/main.go`. Paths are relative to the repository root. Keep each example self-contained.

**Working directory:** The repository root (or the root of a disposable replay copy).

**Baseline replay — requires the listed sources:**

```sh
GOTOOLCHAIN=local go run ./lessons/068-parse-library-error/main.go
```

**Baseline prediction:** Call strconv.Atoi("2"); check err before printing n: `2\n`, exit 0.

**Controlled changed case:** Change only input to "two"; print the stable label `parse failed\n` from the error branch; exit 0. Record the documented syntax-error category without demanding exact message text.

**Changed-case replay:** Repeat the exact baseline command(s) above in the disposable copy after the controlled edit. Source edits and deliberate failures belong only in disposable copies, not the unchanged baseline. Capture each command’s exit status directly; do not hide failures with a successful pipeline or a later command.

**Explanation to establish:** A library’s (int,error) result uses the same ordinary return and branch rules. Consult the contract, not the text of the human-readable error. Convenience statements are pedagogical inferences from the rule, not assertions about historical design motives.

**Documentation:** Library: strconv.Atoi; $GOROOT/src/strconv/number.go. See the [reference guide](../.context/README.md) for installed documentation and source locations. Language guarantees, library contracts, installed implementation details, and single-run observations are different evidence.

**Verification:** Read the complete example and explain its behavior. Run the baseline and controlled variation from the stated working directory; compare exact stdout, stderr, and exit status with the predictions. For an expected failure, confirm the specified compile, runtime, blocking, or race cause rather than accepting any nonzero exit. Apply source changes only in a disposable copy, then rerun the unchanged baseline. Optional exercises can be explored independently; predictions are not substitutes for observed results.
