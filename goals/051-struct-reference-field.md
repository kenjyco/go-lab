# 051 · Trace a copied slice field

**Status:** Specification. Replay requires the listed source files.

**Learning outcome:** Explain a shared element inside independently copied struct values.

**Prerequisites:** [039 · Copy a slice descriptor independently](039-slice-descriptor-copy.md); [040 · Observe shared elements through copied slices](040-slice-shared-elements.md); [050 · Copy an integer struct field](050-struct-field-copy.md)

**Bounded scope:** No deep-clone helper. Explore additional concepts separately.

**Source paths:** `lessons/051-struct-reference-field/main.go`. Paths are relative to the repository root. Keep each example self-contained.

**Working directory:** The repository root (or the root of a disposable replay copy).

**Baseline replay — requires the listed sources:**

```sh
GOTOOLCHAIN=local go run ./lessons/051-struct-reference-field/main.go
```

**Baseline prediction:** a is an anonymous struct with Values=[]int{2}; b=a; b.Values[0]=9; print both first elements: `9 9\n`, exit 0.

**Controlled changed case:** Change only the assigned element value to 8: `8 8\n`, exit 0.

**Changed-case replay:** Repeat the exact baseline command(s) above in the disposable copy after the controlled edit. Source edits and deliberate failures belong only in disposable copies, not the unchanged baseline. Capture each command’s exit status directly; do not hide failures with a successful pipeline or a later command.

**Explanation to establish:** The struct copy contains a copied slice descriptor, whose reference still reaches the same backing array. Independence depends on the values of the copied fields. Convenience statements are pedagogical inferences from the rule, not assertions about historical design motives.

**Documentation:** Spec: Struct types; Representation of values; Assignment statements. See the [reference guide](../.context/README.md) for installed documentation and source locations. Language guarantees, library contracts, installed implementation details, and single-run observations are different evidence.

**Verification:** Read the complete example and explain its behavior. Run the baseline and controlled variation from the stated working directory; compare exact stdout, stderr, and exit status with the predictions. For an expected failure, confirm the specified compile, runtime, blocking, or race cause rather than accepting any nonzero exit. Apply source changes only in a disposable copy, then rerun the unchanged baseline. Optional exercises can be explored independently; predictions are not substitutes for observed results.
