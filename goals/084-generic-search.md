# 084 · Generalize an understood equality search

**Status:** Specification. Replay requires the listed source files.

**Learning outcome:** Explain why a type parameter is justified by the same first-match operation.

**Prerequisites:** [057 · Distinguish a type definition from an alias](057-defined-type-alias.md); [062 · Trace an interface’s dynamic value](062-interface-payload.md); [083 · State and verify a concrete search contract](083-first-match-search.md)

**Bounded scope:** Do not use interface elements or advanced type sets. Explore additional concepts separately.

**Source paths:** `lessons/084-generic-search/main.go`, `lessons/084-generic-search/main_test.go`. Paths are relative to the repository root. Keep each example self-contained.

**Working directory:** The repository root (or the root of a disposable replay copy).

**Baseline replay — requires the listed sources:**

```sh
GOTOOLCHAIN=local go test -v -count=1 -timeout=10s -run '^TestGenericIndex$' ./lessons/084-generic-search
```

**Baseline prediction:** Generalize the known search as Index[T comparable] over []T. Integer [4,7,4] target 4 returns 0; string ["a","b","a"] target "a" returns 0. Retain empty/absent/duplicate checks; pass, exit 0.

**Controlled changed case:** Change only the string probe target to "z" with its paired expected result -1; all fixed cases and the changed probe pass, exit 0.

**Changed-case replay:** Repeat the exact baseline command(s) above in the disposable copy after the controlled edit. Source edits and deliberate failures belong only in disposable copies, not the unchanged baseline. Capture each command’s exit status directly; do not hide failures with a successful pipeline or a later command.

**Explanation to establish:** Equality is the shared behavior, so one type parameter replaces otherwise identical integer and string implementations. Read type parameter syntax and inference on these concrete element types. Convenience statements are pedagogical inferences from the rule, not assertions about historical design motives.

**Documentation:** Spec: Type parameter declarations; Instantiations; Type inference; Type constraints. See the [reference guide](../.context/README.md) for installed documentation and source locations. Language guarantees, library contracts, installed implementation details, and single-run observations are different evidence.

**Verification:** Read the complete example and explain its behavior. Run the baseline and controlled variation from the stated working directory; compare exact stdout, stderr, and exit status with the predictions. For an expected failure, confirm the specified compile, runtime, blocking, or race cause rather than accepting any nonzero exit. Apply source changes only in a disposable copy, then rerun the unchanged baseline. Optional exercises can be explored independently; predictions are not substitutes for observed results. Confirm the named test/example/benchmark actually ran; a no-tests-matched exit 0 is not success.
