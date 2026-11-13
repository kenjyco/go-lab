# 082 · Ask vet a concrete format question

**Status:** Specification. Replay requires the listed source files.

**Learning outcome:** Distinguish static format checking from executing an assertion.

**Prerequisites:** [064 · Read a variadic function’s slice parameter](064-variadic-parameter.md); [065 · Expand a slice into a variadic call](065-slice-expansion.md); [066 · Interpret mixed values in an any variadic parameter](066-any-arguments.md); [067 · Represent failure with an error value](067-error-values.md); [068 · Read a library’s value-and-error contract](068-parse-library-error.md); [069 · Interpret Println’s result values after errors](069-printing-results.md); [080 · Assert one repeatable property](080-test-assertion.md); [081 · Express several cases of one property](081-table-cases.md)

**Bounded scope:** Only the printf analyzer question; no broad lint configuration. Explore additional concepts separately.

**Source paths:** `lessons/082-static-format-check/main.go`, `lessons/082-static-format-check/main_test.go`. Paths are relative to the repository root. Keep each example self-contained.

**Working directory:** The repository root (or the root of a disposable replay copy).

**Baseline replay — requires the listed sources:**

```sh
GOTOOLCHAIN=local go vet ./lessons/082-static-format-check
GOTOOLCHAIN=local go test -v -count=1 -timeout=5s -run '^Example$' ./lessons/082-static-format-check
```

**Baseline prediction:** A tiny program uses fmt.Printf("%d\n", 2); an Example expects 2. Explicit go vet is silent and exits 0; the example also passes, exit 0.

**Controlled changed case:** Change only the Printf argument from integer 2 to string "two": go vet exits nonzero for a format/type mismatch. The same go test command’s default vet check also rejects it before a successful example run.

**Changed-case replay:** Repeat the exact baseline command(s) above in the disposable copy after the controlled edit. Source edits and deliberate failures belong only in disposable copies, not the unchanged baseline. Capture each command’s exit status directly; do not hide failures with a successful pipeline or a later command.

**Explanation to establish:** vet checks a specific class of suspicious usage that type checking of an any variadic argument alone permits. A diagnostic is not a runtime failure or proof of all program properties. Convenience statements are pedagogical inferences from the rule, not assertions about historical design motives.

**Documentation:** Tool: go help vet; go help test. Library: fmt formatting. See the [reference guide](../.context/README.md) for installed documentation and source locations. Language guarantees, library contracts, installed implementation details, and single-run observations are different evidence.

**Verification:** Read the complete example and explain its behavior. Run the baseline and controlled variation from the stated working directory; compare exact stdout, stderr, and exit status with the predictions. For an expected failure, confirm the specified compile, runtime, blocking, or race cause rather than accepting any nonzero exit. Apply source changes only in a disposable copy, then rerun the unchanged baseline. Optional exercises can be explored independently; predictions are not substitutes for observed results. Confirm the named test/example/benchmark actually ran; a no-tests-matched exit 0 is not success.
