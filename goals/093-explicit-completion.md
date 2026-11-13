# 093 · Establish task completion with WaitGroup

**Status:** Specification. Replay requires the listed source files.

**Learning outcome:** Distinguish receiving a value from waiting for all task actions to complete.

**Prerequisites:** [058 · Receive a value in a method](058-value-receiver.md); [059 · Mutate through a pointer receiver](059-pointer-receiver.md); [071 · Call a function stored in a variable](071-function-value.md); [072 · Observe a closure’s access to its enclosing variable](072-captured-variable.md); [074 · Order cleanup on ordinary returns](074-defer-return-order.md); [080 · Assert one repeatable property](080-test-assertion.md); [081 · Express several cases of one property](081-table-cases.md); [082 · Ask vet a concrete format question](082-static-format-check.md); [091 · Launch a goroutine using familiar buffered communication](091-goroutine-launch.md); [092 · Match an unbuffered send with a receive](092-unbuffered-rendezvous.md)

**Bounded scope:** No unsafe removal of Wait or WaitGroup.Go yet. Explore additional concepts separately.

**Source paths:** `lessons/093-explicit-completion/main.go`, `lessons/093-explicit-completion/main_test.go`. Paths are relative to the repository root. Keep each example self-contained.

**Working directory:** The repository root (or the root of a disposable replay copy).

**Baseline replay — requires the listed sources:**

```sh
GOTOOLCHAIN=local go test -v -count=1 -timeout=10s -run '^TestCompletion$' ./lessons/093-explicit-completion
```

**Baseline prediction:** Call Add(1) before launch, defer Done in the worker, receive its unbuffered 7, then Wait. After the send, the worker assigns finished=1. Only after Wait, assert value 7 and finished 1; pass, exit 0.

**Controlled changed case:** Change only the worker’s post-send assignment to finished=2, and the paired expected final value to 2: pass, exit 0. Read finished only after Wait in both cases.

**Changed-case replay:** Repeat the exact baseline command(s) above in the disposable copy after the controlled edit. Source edits and deliberate failures belong only in disposable copies, not the unchanged baseline. Capture each command’s exit status directly; do not hide failures with a successful pipeline or a later command.

**Explanation to establish:** A receive proves the send happened; Wait establishes completion of the worker’s remaining work through the documented synchronization rule. Add precedes launch; Done is deferred; a used WaitGroup must not be copied. Convenience statements are pedagogical inferences from the rule, not assertions about historical design motives.

**Documentation:** Library: sync.WaitGroup.Add; Done; Wait; $GOROOT/src/sync/waitgroup.go. Memory model: synchronization. See the [reference guide](../.context/README.md) for installed documentation and source locations. Language guarantees, library contracts, installed implementation details, and single-run observations are different evidence.

**Verification:** Read the complete example and explain its behavior. Run the baseline and controlled variation from the stated working directory; compare exact stdout, stderr, and exit status with the predictions. For an expected failure, confirm the specified compile, runtime, blocking, or race cause rather than accepting any nonzero exit. Apply source changes only in a disposable copy, then rerun the unchanged baseline. Optional exercises can be explored independently; predictions are not substitutes for observed results. Confirm the named test/example/benchmark actually ran; a no-tests-matched exit 0 is not success.
