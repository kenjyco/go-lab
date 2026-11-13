# 063 · Distinguish nil interfaces from typed nil payloads

**Status:** Specification. Replay requires the listed source files.

**Learning outcome:** Predict nil comparisons without calling a method on a nil pointer.

**Prerequisites:** [052 · Follow a copied pointer to a variable](052-pointer-copy.md); [053 · Observe the nil pointer boundary](053-nil-pointer.md); [062 · Trace an interface’s dynamic value](062-interface-payload.md)

**Bounded scope:** No method invocation as a nil test. Explore additional concepts separately.

**Source paths:** `lessons/063-typed-nil-interface/main.go`. Paths are relative to the repository root. Keep each example self-contained.

**Working directory:** The repository root (or the root of a disposable replay copy).

**Baseline replay — requires the listed sources:**

```sh
GOTOOLCHAIN=local go run ./lessons/063-typed-nil-interface/main.go
```

**Baseline prediction:** Declare nil *T with a pointer method satisfying a small interface; assign p to that interface. Print p==nil, i==nil: `true false\n`, exit 0.

**Controlled changed case:** Change only the interface initializer from p to literal nil: `true true\n`, exit 0.

**Changed-case replay:** Repeat the exact baseline command(s) above in the disposable copy after the controlled edit. Source edits and deliberate failures belong only in disposable copies, not the unchanged baseline. Capture each command’s exit status directly; do not hide failures with a successful pipeline or a later command.

**Explanation to establish:** A nil dynamic pointer still has a dynamic type. A nil interface has neither a dynamic type nor a dynamic value. This distinction will matter to error results. Convenience statements are pedagogical inferences from the rule, not assertions about historical design motives.

**Documentation:** Spec: Interface types; Comparison operators; The zero value. See the [reference guide](../.context/README.md) for installed documentation and source locations. Language guarantees, library contracts, installed implementation details, and single-run observations are different evidence.

**Verification:** Read the complete example and explain its behavior. Run the baseline and controlled variation from the stated working directory; compare exact stdout, stderr, and exit status with the predictions. For an expected failure, confirm the specified compile, runtime, blocking, or race cause rather than accepting any nonzero exit. Apply source changes only in a disposable copy, then rerun the unchanged baseline. Optional exercises can be explored independently; predictions are not substitutes for observed results.
