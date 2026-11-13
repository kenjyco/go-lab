# 058 · Receive a value in a method

**Status:** Specification. Replay requires the listed source files.

**Learning outcome:** Predict a value-receiver result without treating the original receiver as mutated.

**Prerequisites:** [019 · Define a function with an input and result](019-function-result.md); [020 · Trace value assignment into a parameter](020-parameter-copy.md); [052 · Follow a copied pointer to a variable](052-pointer-copy.md); [053 · Observe the nil pointer boundary](053-nil-pointer.md); [057 · Distinguish a type definition from an alias](057-defined-type-alias.md)

**Bounded scope:** Introduce receiver syntax, no pointer method call convenience. Explore additional concepts separately.

**Source paths:** `lessons/058-value-receiver/main.go`. Paths are relative to the repository root. Keep each example self-contained.

**Working directory:** The repository root (or the root of a disposable replay copy).

**Baseline replay — requires the listed sources:**

```sh
GOTOOLCHAIN=local go run ./lessons/058-value-receiver/main.go
```

**Baseline prediction:** Define Count with integer field N and a value-receiver method returning an incremented copy. Starting at N=2, print original.N,result.N: `2 3\n`, exit 0.

**Controlled changed case:** Change only initial N to 5: `5 6\n`, exit 0.

**Changed-case replay:** Repeat the exact baseline command(s) above in the disposable copy after the controlled edit. Source edits and deliberate failures belong only in disposable copies, not the unchanged baseline. Capture each command’s exit status directly; do not hide failures with a successful pipeline or a later command.

**Explanation to establish:** The receiver receives a value just like a parameter. A value receiver containing references could still reach shared storage; value receiver does not mean immutable. Convenience statements are pedagogical inferences from the rule, not assertions about historical design motives.

**Documentation:** Spec: Method declarations; Calls; Method sets. See the [reference guide](../.context/README.md) for installed documentation and source locations. Language guarantees, library contracts, installed implementation details, and single-run observations are different evidence.

**Verification:** Read the complete example and explain its behavior. Run the baseline and controlled variation from the stated working directory; compare exact stdout, stderr, and exit status with the predictions. For an expected failure, confirm the specified compile, runtime, blocking, or race cause rather than accepting any nonzero exit. Apply source changes only in a disposable copy, then rerun the unchanged baseline. Optional exercises can be explored independently; predictions are not substitutes for observed results.
