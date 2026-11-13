# 027 · Read the three-clause loop form

**Status:** Specification. Replay requires the listed source files.

**Learning outcome:** Locate a loop’s initializer, condition, and post statement in one header.

**Prerequisites:** [026 · Trace a condition-only bounded loop](026-bounded-loop.md)

**Bounded scope:** No break/continue lesson or i++ yet. Explore additional concepts separately.

**Source paths:** `lessons/027-three-clause-loop/main.go`. Paths are relative to the repository root. Keep each example self-contained.

**Working directory:** The repository root (or the root of a disposable replay copy).

**Baseline replay — requires the listed sources:**

```sh
GOTOOLCHAIN=local go run ./lessons/027-three-clause-loop/main.go
```

**Baseline prediction:** Use `for i := 0; i < 3; i = i+1` with a body printing i: `0\n1\n2\n`, exit 0.

**Controlled changed case:** Move the initializer before the loop and the post assignment to the end of this simple body, retaining only the condition in the header: identical output, exit 0.

**Changed-case replay:** Repeat the exact baseline command(s) above in the disposable copy after the controlled edit. Source edits and deliberate failures belong only in disposable copies, not the unchanged baseline. Capture each command’s exit status directly; do not hide failures with a successful pipeline or a later command.

**Explanation to establish:** For this body, the header is a compact spelling of the already-understood trace. Note initializer scope; do not claim equivalence for bodies with continue. Convenience statements are pedagogical inferences from the rule, not assertions about historical design motives.

**Documentation:** Spec: For statements; Blocks. See the [reference guide](../.context/README.md) for installed documentation and source locations. Language guarantees, library contracts, installed implementation details, and single-run observations are different evidence.

**Verification:** Read the complete example and explain its behavior. Run the baseline and controlled variation from the stated working directory; compare exact stdout, stderr, and exit status with the predictions. For an expected failure, confirm the specified compile, runtime, blocking, or race cause rather than accepting any nonzero exit. Apply source changes only in a disposable copy, then rerun the unchanged baseline. Optional exercises can be explored independently; predictions are not substitutes for observed results.
