# 080 · Assert one repeatable property

**Status:** Specification. Replay requires the listed source files.

**Learning outcome:** Explain how an assertion detects a regression independently of printed output.

**Prerequisites:** [025 · Choose a branch with a boolean condition](025-boolean-branch.md); [026 · Trace a condition-only bounded loop](026-bounded-loop.md); [027 · Read the three-clause loop form](027-three-clause-loop.md); [028 · Recognize an increment statement](028-increment-statement.md); [029 · Preserve a result with an executable example](029-executable-example.md); [050 · Copy an integer struct field](050-struct-field-copy.md); [051 · Trace a copied slice field](051-struct-reference-field.md); [052 · Follow a copied pointer to a variable](052-pointer-copy.md); [053 · Observe the nil pointer boundary](053-nil-pointer.md); [054 · Separate slice parameter rebinding from element mutation](054-slice-parameter.md); [055 · Separate pointer parameter rebinding from target mutation](055-pointer-parameter.md); [056 · Apply the same parameter rule to a map](056-map-parameter.md); [057 · Distinguish a type definition from an alias](057-defined-type-alias.md); [058 · Receive a value in a method](058-value-receiver.md); [059 · Mutate through a pointer receiver](059-pointer-receiver.md); [060 · Match a method set to an interface requirement](060-interface-method-set.md); [061 · Separate call convenience from interface satisfaction](061-addressable-method-call.md); [077 · Select files belonging to one package](077-package-files.md); [078 · Import a second local package in one module](078-local-module.md); [079 · Observe a package’s exported boundary](079-exported-operation.md)

**Bounded scope:** One assertion before table cases. Explore additional concepts separately.

**Source paths:** `lessons/080-test-assertion/main.go`, `lessons/080-test-assertion/main_test.go`. Paths are relative to the repository root. Keep each example self-contained.

**Working directory:** The repository root (or the root of a disposable replay copy).

**Baseline replay — requires the listed sources:**

```sh
GOTOOLCHAIN=local go test -v -count=1 -timeout=10s -run '^TestDouble$' ./lessons/080-test-assertion
```

**Baseline prediction:** TestDouble(t *testing.T) asserts double(2)==4, reporting got and want on failure. Test passes, exit 0.

**Controlled changed case:** Change only double to return n+1; keep the assertion unchanged: TestDouble fails with got 3, want 4; nonzero exit.

**Changed-case replay:** Repeat the exact baseline command(s) above in the disposable copy after the controlled edit. Source edits and deliberate failures belong only in disposable copies, not the unchanged baseline. Capture each command’s exit status directly; do not hide failures with a successful pipeline or a later command.

**Explanation to establish:** The harness passes a *testing.T; its methods report failures. Pointer parameters and method calls now have established prerequisites. -count=1 forces a real replay; default go test vet checks can reject selected static mistakes before tests run. Convenience statements are pedagogical inferences from the rule, not assertions about historical design motives.

**Documentation:** Library: testing.T; testing.T.Fatalf. Tool: go help test; go help testflag. See the [reference guide](../.context/README.md) for installed documentation and source locations. Language guarantees, library contracts, installed implementation details, and single-run observations are different evidence.

**Verification:** Read the complete example and explain its behavior. Run the baseline and controlled variation from the stated working directory; compare exact stdout, stderr, and exit status with the predictions. For an expected failure, confirm the specified compile, runtime, blocking, or race cause rather than accepting any nonzero exit. Apply source changes only in a disposable copy, then rerun the unchanged baseline. Optional exercises can be explored independently; predictions are not substitutes for observed results. Confirm the named test/example/benchmark actually ran; a no-tests-matched exit 0 is not success.
