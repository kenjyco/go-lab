# 108 · Test a new capability from verified components

**Status:** Conditional investigation; define and review the entry protocol before implementation.

**Learning outcome:** Explain whether composing named verified components adds a capability without conflicting assumptions.

**Prerequisites:** [091 · Launch a goroutine using familiar buffered communication](091-goroutine-launch.md); [092 · Match an unbuffered send with a receive](092-unbuffered-rendezvous.md); [093 · Establish task completion with WaitGroup](093-explicit-completion.md); [094 · Verify a blocked rendezvous within a process bound](094-bounded-blocking.md); [095 · Read the available WaitGroup.Go simplification](095-waitgroup-go.md); [096 · Determine which buffered operation can proceed](096-select-readiness.md); [097 · Let one producer close and a receiver drain](097-producer-closure.md); [098 · Distinguish a sent zero from closed-and-drained](098-closed-receive.md); [099 · Observe a nil channel’s disabled select case](099-nil-channel.md); [100 · Verify local race-enabled execution](100-race-tool-smoke.md); [101 · Protect a whole shared update with a mutex](101-guarded-counter.md); [102 · Observe an unsynchronized update under the race detector](102-race-negative.md); [103 · Observe a cancellation request](103-cancellation-signal.md); [104 · Let cancellation release a blocked producer and join it](104-cancel-blocked-send.md); [105 · Release a producer’s owned resource before completion](105-cancel-owned-resource.md); [106 · Accept the valid outcomes of simultaneous readiness](106-simultaneous-readiness.md); [107 · Evaluate one structure against a simpler baseline](107-structure-evaluation.md)

**Bounded scope:** Conditional investigation. Do not choose a pipeline, queue, shutdown policy, or new component now. If the capability needs multiple new concepts, split and review before work. Explore additional concepts separately.

**Source paths:** `lessons/108-component-composition/contract.go`, `lessons/108-component-composition/contract_test.go`. Paths are relative to the repository root. Keep each example self-contained.

**Working directory:** The repository root (or the root of a disposable replay copy).

**Baseline replay — requires the listed sources:**

```sh
GOTOOLCHAIN=local go test -v -count=1 -timeout=10s -run '^TestCompositionContract$' ./lessons/108-component-composition
```

**Baseline prediction:** After the entry gate below, TestCompositionContract runs the reviewed finite case through the composition and simplest baseline under the same policy. It checks the specified new capability, terminal outcomes, and all ownership/completion obligations; pass, exit 0.

**Controlled changed case:** The approved protocol must change one condition that makes the components’ assumptions collide and state exact allowed terminal outcomes. Replay the same bounded test with those expectations; no accepted item, sender, worker, or owned resource may remain unresolved. Unspecified shutdown behavior cannot count as passing. The test must exit 0 only after asserting all approved terminal outcomes; any deliberately failing protocol must instead name its exact expected nonzero exit category before implementation.

**Changed-case replay:** Repeat the exact baseline command(s) above in the disposable copy after the controlled edit. Source edits and deliberate failures belong only in disposable copies, not the unchanged baseline. Capture each command’s exit status directly; do not hide failures with a successful pipeline or a later command.

**Explanation to establish:** Composition does not automatically preserve component assumptions. Name each prior component and its invariant, the added capability, the collision, and the chosen resolution. Compare with the simplest standard-library arrangement under exactly the same contract. Convenience statements are pedagogical inferences from the rule, not assertions about historical design motives.

**Documentation:** Goal 107 and verified component results; relevant standard-library contracts selected at the entry gate. See the [reference guide](../.context/README.md) for installed documentation and source locations. Language guarantees, library contracts, installed implementation details, and single-run observations are different evidence.

**Specific boundary or evidence:** Entry gate: an accepted result from Goal 107 and individually verified named components, with references to their goals, revisions, and observed results. Write and review an experiment protocol naming the capability, simplest baseline, exact baseline and changed outcomes, source paths, and collision test before implementation. A pipeline example remains illustrative: finite accepted inputs complete exactly once; cancel while one is queued; choose and review completed/cancelled terminal states and drain/reject/abandon policy. Compare a buffered-channel arrangement under the same policy only if that investigation is actually selected.

**Verification:** Read the complete example and explain its behavior. Run the baseline and controlled variation from the stated working directory; compare exact stdout, stderr, and exit status with the predictions. For an expected failure, confirm the specified compile, runtime, blocking, or race cause rather than accepting any nonzero exit. Apply source changes only in a disposable copy, then rerun the unchanged baseline. Optional exercises can be explored independently; predictions are not substitutes for observed results. Confirm the named test/example/benchmark actually ran; a no-tests-matched exit 0 is not success. Verification also requires the reviewed concrete protocol, component/baseline references, observed collision or failure-case results, and an evidence-backed keep/reject decision. Passing a placeholder test cannot verify this investigation.
