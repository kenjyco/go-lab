# 107 · Evaluate one structure against a simpler baseline

**Status:** Conditional investigation; define and review the entry protocol before implementation.

**Learning outcome:** Judge one evidence-selected operation by its invariant, failure case, and standard-library baseline.

**Prerequisites:** [080 · Assert one repeatable property](080-test-assertion.md); [081 · Express several cases of one property](081-table-cases.md); [082 · Ask vet a concrete format question](082-static-format-check.md); [083 · State and verify a concrete search contract](083-first-match-search.md); [084 · Generalize an understood equality search](084-generic-search.md); [085 · Check what a constraint permits](085-constraint-permission.md); [086 · Compare first-match search with slices.Index](086-library-search.md); [087 · Read the library’s underlying-slice constraint](087-underlying-slice-constraint.md); [088 · Measure a bounded search cost claim](088-benchmark-search.md)

**Bounded scope:** Conditional investigation, not a selected data structure. One operation and one bounded question; split and review any additional concept before implementation. Explore additional concepts separately.

**Source paths:** `lessons/107-structure-evaluation/contract.go`, `lessons/107-structure-evaluation/contract_test.go`. Paths are relative to the repository root. Keep each example self-contained.

**Working directory:** The repository root (or the root of a disposable replay copy).

**Baseline replay — requires the listed sources:**

```sh
GOTOOLCHAIN=local go test -v -count=1 -timeout=10s -run '^TestStructureContract$' ./lessons/107-structure-evaluation
```

**Baseline prediction:** After the entry gate below is resolved, TestStructureContract applies the identical reviewed finite trace and failure cases to the candidate and simplest standard-library baseline. Every named invariant and outcome must match the approved protocol; test passes, exit 0. Benchmark only if the selection question actually concerns cost.

**Controlled changed case:** The protocol defined before implementation must name one concrete boundary-changing input or operation and exact outcomes for both implementations. Run it through the same TestStructureContract with unchanged invariant assertions; success is agreement with that approved prediction, exit 0, or the explicitly approved bounded failure category. An unspecified variation cannot be implemented or considered verified.

**Changed-case replay:** Repeat the exact baseline command(s) above in the disposable copy after the controlled edit. Source edits and deliberate failures belong only in disposable copies, not the unchanged baseline. Capture each command’s exit status directly; do not hide failures with a successful pipeline or a later command.

**Explanation to establish:** An operation, invariant, failure behavior, and a common baseline make a structure claim testable. Compare correctness and clarity first; use measured allocations/cost only when relevant. Recognize an established technique by name when evidence supports it; keep the straightforward baseline when it wins. Convenience statements are pedagogical inferences from the rule, not assertions about historical design motives.

**Documentation:** The chosen operation’s version-matched standard-library docs and source, to be named at the entry gate. See the [reference guide](../.context/README.md) for installed documentation and source locations. Language guarantees, library contracts, installed implementation details, and single-run observations are different evidence.

**Specific boundary or evidence:** Entry gate: verified results from earlier goals, a concrete operation worth improving, representative cases, a reason the standard-library baseline might be insufficient, and relevant storage/concurrency prerequisite IDs. Write and review an experiment protocol supplying candidate, policy, exact baseline outputs, changed-case outputs, source files, and comparison before implementation. The listed files and command reserve only an evaluation location. Choose and document policy explicitly. A bounded FIFO ring/slice example (capacity 2→1, reject the second insertion while preserving the first; empty/full/wraparound) is an illustration, not a selection. If that example is chosen, all those cases must be specified then.

**Verification:** Read the complete example and explain its behavior. Run the baseline and controlled variation from the stated working directory; compare exact stdout, stderr, and exit status with the predictions. For an expected failure, confirm the specified compile, runtime, blocking, or race cause rather than accepting any nonzero exit. Apply source changes only in a disposable copy, then rerun the unchanged baseline. Optional exercises can be explored independently; predictions are not substitutes for observed results. Confirm the named test/example/benchmark actually ran; a no-tests-matched exit 0 is not success. Verification also requires the reviewed concrete protocol, component/baseline references, observed collision or failure-case results, and an evidence-backed keep/reject decision. Passing a placeholder test cannot verify this investigation.
