# 099 · Observe a nil channel’s disabled select case

**Status:** Specification. Replay requires the listed source files.

**Learning outcome:** Distinguish nil, open-empty, and closed channel readiness.

**Prerequisites:** [012 · Predict zero values](012-zero-values.md); [052 · Follow a copied pointer to a variable](052-pointer-copy.md); [053 · Observe the nil pointer boundary](053-nil-pointer.md); [096 · Determine which buffered operation can proceed](096-select-readiness.md); [097 · Let one producer close and a receiver drain](097-producer-closure.md); [098 · Distinguish a sent zero from closed-and-drained](098-closed-receive.md)

**Bounded scope:** No unbounded blocking run or nil close. Explore additional concepts separately.

**Source paths:** `lessons/099-nil-channel/main.go`. Paths are relative to the repository root. Keep each example self-contained.

**Working directory:** The repository root (or the root of a disposable replay copy).

**Baseline replay — requires the listed sources:**

```sh
GOTOOLCHAIN=local go run ./lessons/099-nil-channel/main.go
```

**Baseline prediction:** Declare a nil chan int; a select receive with default prints `default\n`, exit 0.

**Controlled changed case:** Replace only initialization with a newly made, immediately closed channel: receive proceeds, printing `received 0 false\n`, exit 0.

**Changed-case replay:** Repeat the exact baseline command(s) above in the disposable copy after the controlled edit. Source edits and deliberate failures belong only in disposable copies, not the unchanged baseline. Capture each command’s exit status directly; do not hide failures with a successful pipeline or a later command.

**Explanation to establish:** Nil send/receive operations cannot proceed; closed-channel receives can. An open-empty channel also has no ready receive here but can later receive a sent value. This permits disabling a select case; no spin loop is needed. Convenience statements are pedagogical inferences from the rule, not assertions about historical design motives.

**Documentation:** Spec: Channel types; Receive operator; Select statements. See the [reference guide](../.context/README.md) for installed documentation and source locations. Language guarantees, library contracts, installed implementation details, and single-run observations are different evidence.

**Verification:** Read the complete example and explain its behavior. Run the baseline and controlled variation from the stated working directory; compare exact stdout, stderr, and exit status with the predictions. For an expected failure, confirm the specified compile, runtime, blocking, or race cause rather than accepting any nonzero exit. Apply source changes only in a disposable copy, then rerun the unchanged baseline. Optional exercises can be explored independently; predictions are not substitutes for observed results.
