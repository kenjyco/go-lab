# 053 · Observe the nil pointer boundary

**Status:** Specification. Replay requires the listed source files.

**Learning outcome:** Identify a nil pointer before explaining a dereference failure.

**Prerequisites:** [012 · Predict zero values](012-zero-values.md); [052 · Follow a copied pointer to a variable](052-pointer-copy.md)

**Bounded scope:** No recover or allocation-lifetime inference. Explore additional concepts separately.

**Source paths:** `lessons/053-nil-pointer/main.go`. Paths are relative to the repository root. Keep each example self-contained.

**Working directory:** The repository root (or the root of a disposable replay copy).

**Baseline replay — requires the listed sources:**

```sh
GOTOOLCHAIN=local go run ./lessons/053-nil-pointer/main.go
```

**Baseline prediction:** Repeat n=2,p=&n,q=p; *q=9; print n: `9\n`, exit 0.

**Controlled changed case:** Insert only `q = nil` before dereferencing: runtime nil-pointer panic, nonzero exit, no successful value line.

**Changed-case replay:** Repeat the exact baseline command(s) above in the disposable copy after the controlled edit. Source edits and deliberate failures belong only in disposable copies, not the unchanged baseline. Capture each command’s exit status directly; do not hide failures with a successful pipeline or a later command.

**Explanation to establish:** nil is the zero pointer value and does not designate a variable. This changed case follows the introduction of pointer syntax. Convenience statements are pedagogical inferences from the rule, not assertions about historical design motives.

**Documentation:** Spec: Pointer types; The zero value; Address operators. See the [reference guide](../.context/README.md) for installed documentation and source locations. Language guarantees, library contracts, installed implementation details, and single-run observations are different evidence.

**Verification:** Read the complete example and explain its behavior. Run the baseline and controlled variation from the stated working directory; compare exact stdout, stderr, and exit status with the predictions. For an expected failure, confirm the specified compile, runtime, blocking, or race cause rather than accepting any nonzero exit. Apply source changes only in a disposable copy, then rerun the unchanged baseline. Optional exercises can be explored independently; predictions are not substitutes for observed results.
