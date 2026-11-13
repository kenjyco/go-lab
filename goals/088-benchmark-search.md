# 088 · Measure a bounded search cost claim

**Status:** Specification. Replay requires the listed source files.

**Learning outcome:** Distinguish an algorithmic comparison-count prediction from measured timings.

**Prerequisites:** [080 · Assert one repeatable property](080-test-assertion.md); [081 · Express several cases of one property](081-table-cases.md); [082 · Ask vet a concrete format question](082-static-format-check.md); [083 · State and verify a concrete search contract](083-first-match-search.md); [084 · Generalize an understood equality search](084-generic-search.md); [085 · Check what a constraint permits](085-constraint-permission.md); [086 · Compare first-match search with slices.Index](086-library-search.md); [087 · Read the library’s underlying-slice constraint](087-underlying-slice-constraint.md)

**Bounded scope:** Benchmark only this established operation; no structure selection. Explore additional concepts separately.

**Source paths:** `lessons/088-benchmark-search/search.go`, `lessons/088-benchmark-search/search_test.go`. Paths are relative to the repository root. Keep each example self-contained.

**Working directory:** The repository root (or the root of a disposable replay copy).

**Baseline replay — requires the listed sources:**

```sh
GOTOOLCHAIN=local go test -v -count=1 -timeout=10s -run '^TestIndexContract$' ./lessons/088-benchmark-search
GOTOOLCHAIN=local go test -run '^$' -bench '^BenchmarkIndex$' -benchmem -benchtime=200ms -count=5 -timeout=60s ./lessons/088-benchmark-search
```

**Baseline prediction:** Benchmark absent-target search for both custom first-match and slices.Index with identical integer input length 8. Both must return -1. Use B.Loop, setup outside the measured loop, and a checked result; collect five samples with allocations. Commands succeed, exit 0; no promised timing winner.

**Controlled changed case:** Change only shared inputSize from 8 to 1024. Both implementations still return -1 and use identical inputs. Collect the same five samples, exit 0. The linear custom operation examines more elements; nanoseconds and relative winners remain measurements.

**Changed-case replay:** Repeat the exact baseline command(s) above in the disposable copy after the controlled edit. Source edits and deliberate failures belong only in disposable copies, not the unchanged baseline. Capture each command’s exit status directly; do not hide failures with a successful pipeline or a later command.

**Explanation to establish:** State the exact operation and input shape before a cost claim. Record toolchain, machine, sizes, allocations, samples, and variability; inspect setup and result use for a fair comparison. No performance conclusion from one sample. Convenience statements are pedagogical inferences from the rule, not assertions about historical design motives.

**Documentation:** Library: testing.B.Loop; $GOROOT/src/testing/benchmark.go. Tool: go help testflag. See the [reference guide](../.context/README.md) for installed documentation and source locations. Language guarantees, library contracts, installed implementation details, and single-run observations are different evidence.

**Specific boundary or evidence:**  TestIndexContract preserves correctness before measurement. BenchmarkIndex uses two sub-benchmarks (custom and standard), the same shared inputSize, and B.Loop; report that samples use a 200ms benchtime. The five samples are evidence to assess, not a promised statistically decisive result.

**Verification:** Read the complete example and explain its behavior. Run the baseline and controlled variation from the stated working directory; compare exact stdout, stderr, and exit status with the predictions. For an expected failure, confirm the specified compile, runtime, blocking, or race cause rather than accepting any nonzero exit. Apply source changes only in a disposable copy, then rerun the unchanged baseline. Optional exercises can be explored independently; predictions are not substitutes for observed results. Confirm the named test/example/benchmark actually ran; a no-tests-matched exit 0 is not success.
