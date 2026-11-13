# 062 · Trace an interface’s dynamic value

**Status:** Specification. Replay requires the listed source files.

**Learning outcome:** Predict whether an interface reports an old struct field or an updated target.

**Prerequisites:** [020 · Trace value assignment into a parameter](020-parameter-copy.md); [050 · Copy an integer struct field](050-struct-field-copy.md); [051 · Trace a copied slice field](051-struct-reference-field.md); [052 · Follow a copied pointer to a variable](052-pointer-copy.md); [053 · Observe the nil pointer boundary](053-nil-pointer.md); [054 · Separate slice parameter rebinding from element mutation](054-slice-parameter.md); [055 · Separate pointer parameter rebinding from target mutation](055-pointer-parameter.md); [056 · Apply the same parameter rule to a map](056-map-parameter.md); [057 · Distinguish a type definition from an alias](057-defined-type-alias.md); [058 · Receive a value in a method](058-value-receiver.md); [059 · Mutate through a pointer receiver](059-pointer-receiver.md); [060 · Match a method set to an interface requirement](060-interface-method-set.md); [061 · Separate call convenience from interface satisfaction](061-addressable-method-call.md)

**Bounded scope:** One small self-contained observation of the outcome above. Use already-established syntax; stop once this prediction and variation are explained. Explore additional concepts separately.

**Source paths:** `lessons/062-interface-payload/main.go`. Paths are relative to the repository root. Keep each example self-contained.

**Working directory:** The repository root (or the root of a disposable replay copy).

**Baseline replay — requires the listed sources:**

```sh
GOTOOLCHAIN=local go run ./lessons/062-interface-payload/main.go
```

**Baseline prediction:** Count has a value-receiver Value() int. Store original (N=2) in interface{ Value() int }, then set original.N=9; print interface.Value(): `2\n`, exit 0.

**Controlled changed case:** Change only the interface initializer to &original: `9\n`, exit 0.

**Changed-case replay:** Repeat the exact baseline command(s) above in the disposable copy after the controlled edit. Source edits and deliberate failures belong only in disposable copies, not the unchanged baseline. Capture each command’s exit status directly; do not hide failures with a successful pipeline or a later command.

**Explanation to establish:** An interface holds a dynamic type and dynamic value. Assignment copies that value; pointers and references retain their usual behavior. An interface is not automatically a live view of its source variable. Convenience statements are pedagogical inferences from the rule, not assertions about historical design motives.

**Documentation:** Spec: Interface types; Representation of values; Assignment statements. See the [reference guide](../.context/README.md) for installed documentation and source locations. Language guarantees, library contracts, installed implementation details, and single-run observations are different evidence.

**Verification:** Read the complete example and explain its behavior. Run the baseline and controlled variation from the stated working directory; compare exact stdout, stderr, and exit status with the predictions. For an expected failure, confirm the specified compile, runtime, blocking, or race cause rather than accepting any nonzero exit. Apply source changes only in a disposable copy, then rerun the unchanged baseline. Optional exercises can be explored independently; predictions are not substitutes for observed results.
