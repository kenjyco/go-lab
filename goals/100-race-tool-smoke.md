# 100 · Verify local race-enabled execution

**Status:** Specification. Replay requires the listed source files.

**Learning outcome:** Separate race-tool availability evidence from successful instrumented execution.

**Prerequisites:** [050 · Copy an integer struct field](050-struct-field-copy.md); [051 · Trace a copied slice field](051-struct-reference-field.md); [052 · Follow a copied pointer to a variable](052-pointer-copy.md); [053 · Observe the nil pointer boundary](053-nil-pointer.md); [054 · Separate slice parameter rebinding from element mutation](054-slice-parameter.md); [055 · Separate pointer parameter rebinding from target mutation](055-pointer-parameter.md); [056 · Apply the same parameter rule to a map](056-map-parameter.md); [057 · Distinguish a type definition from an alias](057-defined-type-alias.md); [058 · Receive a value in a method](058-value-receiver.md); [059 · Mutate through a pointer receiver](059-pointer-receiver.md); [074 · Order cleanup on ordinary returns](074-defer-return-order.md); [080 · Assert one repeatable property](080-test-assertion.md); [081 · Express several cases of one property](081-table-cases.md); [082 · Ask vet a concrete format question](082-static-format-check.md); [091 · Launch a goroutine using familiar buffered communication](091-goroutine-launch.md); [092 · Match an unbuffered send with a receive](092-unbuffered-rendezvous.md); [093 · Establish task completion with WaitGroup](093-explicit-completion.md); [094 · Verify a blocked rendezvous within a process bound](094-bounded-blocking.md); [095 · Read the available WaitGroup.Go simplification](095-waitgroup-go.md)

**Bounded scope:** Do this before the shared-counter lesson. Record Go version, target, CGO and C compiler. If instrumented execution fails, stop the dependent progression and preserve evidence; no fallback to uninstrumented verification. Explore additional concepts separately.

**Source paths:** `lessons/100-race-tool-smoke/main.go`, `lessons/100-race-tool-smoke/main_test.go`. Paths are relative to the repository root. Keep each example self-contained.

**Working directory:** The repository root (or the root of a disposable replay copy).

**Baseline replay — requires the listed sources:**

```sh
GOTOOLCHAIN=local go test -race -v -count=1 -timeout=10s -run '^TestRaceSmoke$' ./lessons/100-race-tool-smoke
```

**Baseline prediction:** A tiny TestRaceSmoke assigns result=7 in one worker and reads it only after Wait. A bounded go test -race actually builds and runs, assertion passes with no race report, exit 0.

**Controlled changed case:** Change only result to 8 and the paired expected result to 8; instrumented replay again passes with no race report, exit 0.

**Changed-case replay:** Repeat the exact baseline command(s) above in the disposable copy after the controlled edit. Source edits and deliberate failures belong only in disposable copies, not the unchanged baseline. Capture each command’s exit status directly; do not hide failures with a successful pipeline or a later command.

**Explanation to establish:** The Wait synchronization explains why the access is safe. This smoke test establishes local race-instrumented compilation and execution, not universal race freedom or detector completeness. Convenience statements are pedagogical inferences from the rule, not assertions about historical design motives.

**Documentation:** Tool: go help build, -race; go help testflag. Source: $GOROOT/src/internal/platform/supported.go; $GOROOT/src/runtime/race/race_darwin_arm64.go. See the [reference guide](../.context/README.md) for installed documentation and source locations. Language guarantees, library contracts, installed implementation details, and single-run observations are different evidence.

**Verification:** Read the complete example and explain its behavior. Run the baseline and controlled variation from the stated working directory; compare exact stdout, stderr, and exit status with the predictions. For an expected failure, confirm the specified compile, runtime, blocking, or race cause rather than accepting any nonzero exit. Apply source changes only in a disposable copy, then rerun the unchanged baseline. Optional exercises can be explored independently; predictions are not substitutes for observed results. Confirm the named test/example/benchmark actually ran; a no-tests-matched exit 0 is not success.
