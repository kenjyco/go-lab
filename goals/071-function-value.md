# 071 · Call a function stored in a variable

**Status:** Specification. Replay requires the listed source files.

**Learning outcome:** Predict invocation through a function value.

**Prerequisites:** [015 · Locate a binding’s lexical scope](015-lexical-scope.md); [016 · Distinguish a new inner binding from assignment](016-shadowed-bindings.md); [017 · Observe standardized source layout](017-standard-layout.md); [018 · Observe a newline that changes parsing](018-semicolon-boundary.md); [019 · Define a function with an input and result](019-function-result.md); [020 · Trace value assignment into a parameter](020-parameter-copy.md); [052 · Follow a copied pointer to a variable](052-pointer-copy.md); [053 · Observe the nil pointer boundary](053-nil-pointer.md)

**Bounded scope:** Separate function values from captured-variable behavior; no callbacks framework. Explore additional concepts separately.

**Source paths:** `lessons/071-function-value/main.go`. Paths are relative to the repository root. Keep each example self-contained.

**Working directory:** The repository root (or the root of a disposable replay copy).

**Baseline replay — requires the listed sources:**

```sh
GOTOOLCHAIN=local go run ./lessons/071-function-value/main.go
```

**Baseline prediction:** Assign the known double function to f and print f(2): `4\n`, exit 0.

**Controlled changed case:** Change only the argument to 5: `10\n`, exit 0.

**Changed-case replay:** Repeat the exact baseline command(s) above in the disposable copy after the controlled edit. Source edits and deliberate failures belong only in disposable copies, not the unchanged baseline. Capture each command’s exit status directly; do not hide failures with a successful pipeline or a later command.

**Explanation to establish:** Functions can be values with a function type. A non-nil function value can be called; the zero function value is nil and cannot be called. Convenience statements are pedagogical inferences from the rule, not assertions about historical design motives.

**Documentation:** Spec: Function types; Calls; The zero value. See the [reference guide](../.context/README.md) for installed documentation and source locations. Language guarantees, library contracts, installed implementation details, and single-run observations are different evidence.

**Verification:** Read the complete example and explain its behavior. Run the baseline and controlled variation from the stated working directory; compare exact stdout, stderr, and exit status with the predictions. For an expected failure, confirm the specified compile, runtime, blocking, or race cause rather than accepting any nonzero exit. Apply source changes only in a disposable copy, then rerun the unchanged baseline. Optional exercises can be explored independently; predictions are not substitutes for observed results.
