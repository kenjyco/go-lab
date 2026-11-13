# 090 · Trace a copied channel value

**Status:** Specification. Replay requires the listed source files.

**Learning outcome:** Predict that copied channel values refer to the same communication object.

**Prerequisites:** [013 · Separate a copied value from its original binding](013-assign-copied-value.md); [089 · Send and receive through a buffered channel](089-buffered-channel.md)

**Bounded scope:** One reference-copy versus allocation observation using capacity-one buffered channels; no goroutines or blocking operation. Explore additional concepts separately.

**Source paths:** `lessons/090-channel-reference/main.go`. Paths are relative to the repository root. Keep each example self-contained.

**Working directory:** The repository root (or the root of a disposable replay copy).

**Baseline replay — requires the listed sources:**

```sh
GOTOOLCHAIN=local go run ./lessons/090-channel-reference/main.go
```

**Baseline prediction:** Create one capacity-one buffered channel with `a := make(chan int, 1)` and copy its reference with `b := a`. Send 7 through b using `b <- 7`, print `fmt.Println(len(a), len(b))`, then receive and print with `fmt.Println(<-b)`. Exact stdout: `1 1\n7\n`, exit 0.

**Controlled changed case:** Change only the binding `b := a` to `b := make(chan int, 1)`. Leave the send through b, both length observations, and the receive from b unchanged. Exact stdout: `0 1\n7\n`, exit 0. No other edit is needed.

**Changed-case replay:** Repeat the exact baseline command(s) above in the disposable copy after the controlled edit. Source edits and deliberate failures belong only in disposable copies, not the unchanged baseline. Capture each command’s exit status directly; do not hide failures with a successful pipeline or a later command.

**Explanation to establish:** Channel assignment copies a reference to the same channel, while make creates another channel with its own buffer. After the send through b, the baseline bindings both observe length 1; in the variation, a remains empty and b has length 1. Channel length is an already-established observation, and no concurrent activity occurs. In both cases the single send has available buffer capacity and b contains 7 before the receive, so neither operation blocks. No pointer-address output is needed. Convenience statements are pedagogical inferences from the rule, not assertions about historical design motives.

**Documentation:** Spec: Channel types; Representation of values; Assignment statements; Length and capacity. See the [reference guide](../.context/README.md) for installed documentation and source locations. Language guarantees, library contracts, installed implementation details, and single-run observations are different evidence.

**Verification:** Read the complete example and explain its behavior. Run the baseline and controlled variation from the stated working directory; compare exact stdout, stderr, and exit status with the predictions. For an expected failure, confirm the specified compile, runtime, blocking, or race cause rather than accepting any nonzero exit. Apply source changes only in a disposable copy, then rerun the unchanged baseline. Optional exercises can be explored independently; predictions are not substitutes for observed results.
