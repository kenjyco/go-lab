# 059 · Mutate through a pointer receiver

**Status:** Specification. Replay requires the listed source files.

**Learning outcome:** Predict an explicit pointer-receiver method’s effect on its target.

**Prerequisites:** [058 · Receive a value in a method](058-value-receiver.md)

**Bounded scope:** No interface yet. Explore additional concepts separately.

**Source paths:** `lessons/059-pointer-receiver/main.go`. Paths are relative to the repository root. Keep each example self-contained.

**Working directory:** The repository root (or the root of a disposable replay copy).

**Baseline replay — requires the listed sources:**

```sh
GOTOOLCHAIN=local go run ./lessons/059-pointer-receiver/main.go
```

**Baseline prediction:** Define (*Count).Inc to increment N; with c.N=2, call `(&c).Inc()` and print c.N: `3\n`, exit 0.

**Controlled changed case:** Change only initial c.N to 5: `6\n`, exit 0.

**Changed-case replay:** Repeat the exact baseline command(s) above in the disposable copy after the controlled edit. Source edits and deliberate failures belong only in disposable copies, not the unchanged baseline. Capture each command’s exit status directly; do not hide failures with a successful pipeline or a later command.

**Explanation to establish:** The receiver receives a pointer value and follows it to modify c. Use the explicit pointer call before studying implicit address-taking. Convenience statements are pedagogical inferences from the rule, not assertions about historical design motives.

**Documentation:** Spec: Method declarations; Selectors; Calls. See the [reference guide](../.context/README.md) for installed documentation and source locations. Language guarantees, library contracts, installed implementation details, and single-run observations are different evidence.

**Verification:** Read the complete example and explain its behavior. Run the baseline and controlled variation from the stated working directory; compare exact stdout, stderr, and exit status with the predictions. For an expected failure, confirm the specified compile, runtime, blocking, or race cause rather than accepting any nonzero exit. Apply source changes only in a disposable copy, then rerun the unchanged baseline. Optional exercises can be explored independently; predictions are not substitutes for observed results.
