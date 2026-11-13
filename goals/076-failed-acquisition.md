# 076 · Avoid cleanup when acquisition fails

**Status:** Specification. Replay requires the listed source files.

**Learning outcome:** Predict whether ownership and cleanup exist after a failed open.

**Prerequisites:** [075 · Give an acquired file one closer](075-owned-file-cleanup.md)

**Bounded scope:** Failed acquisition, separate from early return after success. Explore additional concepts separately.

**Source paths:** `lessons/076-failed-acquisition/main.go`, `lessons/076-failed-acquisition/fixture.txt`. Paths are relative to the repository root. Keep each example self-contained.

**Working directory:** The repository root (or the root of a disposable replay copy).

**Baseline replay — requires the listed sources:**

```sh
GOTOOLCHAIN=local go run ./lessons/076-failed-acquisition/main.go
```

**Baseline prediction:** Open this goal’s read-only fixture; after successful acquisition, call the known one-closer helper. Print `acquired true\nclose calls 1\n`, verify Close succeeds; exit 0.

**Controlled changed case:** Change only the fixture basename to `missing.txt`, which must not exist in the disposable replay. Handle errors.Is(err,os.ErrNotExist); print `acquired false\nclose calls 0\n`, exit 0; no dereference, use, or Close of a failed handle.

**Changed-case replay:** Repeat the exact baseline command(s) above in the disposable copy after the controlled edit. Source edits and deliberate failures belong only in disposable copies, not the unchanged baseline. Capture each command’s exit status directly; do not hide failures with a successful pipeline or a later command.

**Explanation to establish:** Failure to acquire creates no owned resource. Register cleanup only after checking success. Treat an unexpected environmental error as failed verification, not as the planned missing-file result. Convenience statements are pedagogical inferences from the rule, not assertions about historical design motives.

**Documentation:** Library: os.Open; os.ErrNotExist; errors.Is. See the [reference guide](../.context/README.md) for installed documentation and source locations. Language guarantees, library contracts, installed implementation details, and single-run observations are different evidence.

**Specific boundary or evidence:** Include only fixture.txt (single line `sample`) beside main.go; missing.txt is intentionally absent. The goal’s implementation must remain self-contained.

**Verification:** Read the complete example and explain its behavior. Run the baseline and controlled variation from the stated working directory; compare exact stdout, stderr, and exit status with the predictions. For an expected failure, confirm the specified compile, runtime, blocking, or race cause rather than accepting any nonzero exit. Apply source changes only in a disposable copy, then rerun the unchanged baseline. Optional exercises can be explored independently; predictions are not substitutes for observed results.
