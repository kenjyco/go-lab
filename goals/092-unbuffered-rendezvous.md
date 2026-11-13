# 092 · Match an unbuffered send with a receive

**Status:** Specification. Replay requires the listed source files.

**Learning outcome:** Explain why an unbuffered communication needs a matching participant.

**Prerequisites:** [091 · Launch a goroutine using familiar buffered communication](091-goroutine-launch.md)

**Bounded scope:** No WaitGroup or blocking negative yet. Explore additional concepts separately.

**Source paths:** `lessons/092-unbuffered-rendezvous/main.go`, `lessons/092-unbuffered-rendezvous/main_test.go`. Paths are relative to the repository root. Keep each example self-contained.

**Working directory:** The repository root (or the root of a disposable replay copy).

**Baseline replay — requires the listed sources:**

```sh
GOTOOLCHAIN=local go test -v -count=1 -timeout=5s -run '^Example$' ./lessons/092-unbuffered-rendezvous/main.go ./lessons/092-unbuffered-rendezvous/main_test.go
```

**Baseline prediction:** Use make(chan int) and a launched worker whose sole action sends 7 then returns. Main receives and prints 7; bounded Example passes, exit 0.

**Controlled changed case:** Change only channel capacity from unbuffered to 1: same `7\n`, pass, exit 0. Explain that buffered send can proceed with space whereas unbuffered send needs the receiver; output alone does not expose scheduling.

**Changed-case replay:** Repeat the exact baseline command(s) above in the disposable copy after the controlled edit. Source edits and deliberate failures belong only in disposable copies, not the unchanged baseline. Capture each command’s exit status directly; do not hide failures with a successful pipeline or a later command.

**Explanation to establish:** The communication rendezvous lets sender and receiver participate in one transfer. Receipt still is not evidence of the sender’s subsequent return. Do not remove go in this step; the failure observation follows explicit completion. Convenience statements are pedagogical inferences from the rule, not assertions about historical design motives.

**Documentation:** Spec: Channel types; Send statements; Receive operator. Memory model: Channel communication. See the [reference guide](../.context/README.md) for installed documentation and source locations. Language guarantees, library contracts, installed implementation details, and single-run observations are different evidence.

**Verification:** Read the complete example and explain its behavior. Run the baseline and controlled variation from the stated working directory; compare exact stdout, stderr, and exit status with the predictions. For an expected failure, confirm the specified compile, runtime, blocking, or race cause rather than accepting any nonzero exit. Apply source changes only in a disposable copy, then rerun the unchanged baseline. Optional exercises can be explored independently; predictions are not substitutes for observed results. Confirm the named test/example/benchmark actually ran; a no-tests-matched exit 0 is not success.
