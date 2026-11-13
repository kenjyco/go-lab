# 102 · Observe an unsynchronized update under the race detector

**Status:** Specification. Replay requires the listed source files.

**Learning outcome:** Interpret a race diagnostic without predicting a racy numeric result.

**Prerequisites:** [100 · Verify local race-enabled execution](100-race-tool-smoke.md); [101 · Protect a whole shared update with a mutex](101-guarded-counter.md)

**Bounded scope:** A separate negative race specimen. Keep the normal lesson baseline safe; run the unsafe variation only in a disposable copy and retain its diagnostic output. Explore additional concepts separately.

**Source paths:** `lessons/102-race-negative/main.go`, `lessons/102-race-negative/main_test.go`. Paths are relative to the repository root. Keep each example self-contained.

**Working directory:** The repository root (or the root of a disposable replay copy).

**Baseline replay — requires the listed sources:**

```sh
GOTOOLCHAIN=local go test -race -v -count=1 -timeout=10s -run '^TestCounterRace$' ./lessons/102-race-negative
```

**Baseline prediction:** Use a separate small two-worker counter specimen with the established locking and completion protocol; race-enabled test passes with no report, exit 0. Keep the mutex as a field of the shared counter struct, so removing its guard calls in the variation does not create an unrelated unused-variable/import error; sync is still used for WaitGroup.

**Controlled changed case:** In the disposable changed specimen, remove only the mutex protection around each increment; retain worker launch and joining. Require a data-race diagnostic locating the shared accesses and nonzero test exit. The racy final number is unspecified and is not the acceptance oracle.

**Changed-case replay:** Repeat the exact baseline command(s) above in the disposable copy after the controlled edit. Source edits and deliberate failures belong only in disposable copies, not the unchanged baseline. Capture each command’s exit status directly; do not hide failures with a successful pipeline or a later command.

**Explanation to establish:** A successful schedule or plausible count cannot prove race freedom. Detector silence cannot close the negative case. Preserve the diagnostic and relate it to missing synchronization, not to a guessed lost-update count. Convenience statements are pedagogical inferences from the rule, not assertions about historical design motives.

**Documentation:** Tool: race detector via go test -race. Memory model: data races; Locks. See the [reference guide](../.context/README.md) for installed documentation and source locations. Language guarantees, library contracts, installed implementation details, and single-run observations are different evidence.

**Specific boundary or evidence:** Use one bounded run initially. If it produces no race diagnostic, inspect instrumented execution and the actual accesses; at most two additional bounded diagnostic runs are allowed before recording that the race could not be demonstrated. Do not accept silence or loop indefinitely until a desired result.

**Verification:** Read the complete example and explain its behavior. Run the baseline and controlled variation from the stated working directory; compare exact stdout, stderr, and exit status with the predictions. For an expected failure, confirm the specified compile, runtime, blocking, or race cause rather than accepting any nonzero exit. Apply source changes only in a disposable copy, then rerun the unchanged baseline. Optional exercises can be explored independently; predictions are not substitutes for observed results. Confirm the named test/example/benchmark actually ran; a no-tests-matched exit 0 is not success.
