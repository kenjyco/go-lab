# 091 · Launch a goroutine using familiar buffered communication

**Status:** Specification. Replay requires the listed source files.

**Learning outcome:** Recognize a go statement and predict its communicated value without claiming a join.

**Prerequisites:** [058 · Receive a value in a method](058-value-receiver.md); [059 · Mutate through a pointer receiver](059-pointer-receiver.md); [071 · Call a function stored in a variable](071-function-value.md); [072 · Observe a closure’s access to its enclosing variable](072-captured-variable.md); [074 · Order cleanup on ordinary returns](074-defer-return-order.md); [080 · Assert one repeatable property](080-test-assertion.md); [081 · Express several cases of one property](081-table-cases.md); [082 · Ask vet a concrete format question](082-static-format-check.md); [089 · Send and receive through a buffered channel](089-buffered-channel.md); [090 · Trace a copied channel value](090-channel-reference.md)

**Bounded scope:** No sleeps, schedule-specific logs, or shared-memory mutation. Explore additional concepts separately.

**Source paths:** `lessons/091-goroutine-launch/main.go`, `lessons/091-goroutine-launch/main_test.go`. Paths are relative to the repository root. Keep each example self-contained.

**Working directory:** The repository root (or the root of a disposable replay copy).

**Baseline replay — requires the listed sources:**

```sh
GOTOOLCHAIN=local go test -v -count=1 -timeout=5s -run '^Example$' ./lessons/091-goroutine-launch/main.go ./lessons/091-goroutine-launch/main_test.go
```

**Baseline prediction:** A function literal’s sole action sends 7 into a capacity-one channel, then returns. Launch it with go; main receives and prints 7. A bounded Example invoking main passes with `7\n`, exit 0.

**Controlled changed case:** Change only the worker’s sent value to 8 and the Example expectation to 8: `8\n`, pass, exit 0.

**Changed-case replay:** Repeat the exact baseline command(s) above in the disposable copy after the controlled edit. Source edits and deliberate failures belong only in disposable copies, not the unchanged baseline. Capture each command’s exit status directly; do not hide failures with a successful pipeline or a later command.

**Explanation to establish:** go starts the call concurrently. Buffering is already understood. The receive proves communication happened; it does not prove the worker has returned. There is no work after the send, so return is the worker’s remaining path. Do not introduce unbuffered rendezvous or a completion claim here. Convenience statements are pedagogical inferences from the rule, not assertions about historical design motives.

**Documentation:** Spec: Go statements. Memory model: Goroutine creation; Goroutine destruction; Channel communication. See the [reference guide](../.context/README.md) for installed documentation and source locations. Language guarantees, library contracts, installed implementation details, and single-run observations are different evidence.

**Specific boundary or evidence:** Use the existing example harness with a 5s test timeout to bound unexpected blocking. The test timeout bounds the observation; it does not introduce a new concurrency concept.

**Verification:** Read the complete example and explain its behavior. Run the baseline and controlled variation from the stated working directory; compare exact stdout, stderr, and exit status with the predictions. For an expected failure, confirm the specified compile, runtime, blocking, or race cause rather than accepting any nonzero exit. Apply source changes only in a disposable copy, then rerun the unchanged baseline. Optional exercises can be explored independently; predictions are not substitutes for observed results. Confirm the named test/example/benchmark actually ran; a no-tests-matched exit 0 is not success.
