# 061 · Separate call convenience from interface satisfaction

**Status:** Specification. Replay requires the listed source files.

**Learning outcome:** Explain why an addressable variable can call a pointer method directly.

**Prerequisites:** [060 · Match a method set to an interface requirement](060-interface-method-set.md)

**Bounded scope:** Do not introduce method expressions or method values. Explore additional concepts separately.

**Source paths:** `lessons/061-addressable-method-call/main.go`. Paths are relative to the repository root. Keep each example self-contained.

**Working directory:** The repository root (or the root of a disposable replay copy).

**Baseline replay — requires the listed sources:**

```sh
GOTOOLCHAIN=local go run ./lessons/061-addressable-method-call/main.go
```

**Baseline prediction:** With the familiar Count and c.N=2, call `c.Inc()` and print c.N: `3\n`, exit 0.

**Controlled changed case:** Replace only the call with `(&c).Inc()`: identical result, exit 0.

**Changed-case replay:** Repeat the exact baseline command(s) above in the disposable copy after the controlled edit. Source edits and deliberate failures belong only in disposable copies, not the unchanged baseline. Capture each command’s exit status directly; do not hide failures with a successful pipeline or a later command.

**Explanation to establish:** The addressable variable permits implicit address-taking for the method call. This convenience does not add Inc to Count’s method set or make Count satisfy the preceding interface. Convenience statements are pedagogical inferences from the rule, not assertions about historical design motives.

**Documentation:** Spec: Calls; Method sets. See the [reference guide](../.context/README.md) for installed documentation and source locations. Language guarantees, library contracts, installed implementation details, and single-run observations are different evidence.

**Verification:** Read the complete example and explain its behavior. Run the baseline and controlled variation from the stated working directory; compare exact stdout, stderr, and exit status with the predictions. For an expected failure, confirm the specified compile, runtime, blocking, or race cause rather than accepting any nonzero exit. Apply source changes only in a disposable copy, then rerun the unchanged baseline. Optional exercises can be explored independently; predictions are not substitutes for observed results.
