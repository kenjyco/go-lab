# 079 · Observe a package’s exported boundary

**Status:** Specification. Replay requires the listed source files.

**Learning outcome:** Predict which existing operation another package may call.

**Prerequisites:** [077 · Select files belonging to one package](077-package-files.md); [078 · Import a second local package in one module](078-local-module.md)

**Bounded scope:** Reuse the single existing root module. Explore additional concepts separately.

**Source paths:** `lessons/079-exported-operation/main.go`, `lessons/079-exported-operation/calc/calc.go`. Paths are relative to the repository root. Keep each example self-contained.

**Working directory:** The repository root (or the root of a disposable replay copy).

**Baseline replay — requires the listed sources:**

```sh
GOTOOLCHAIN=local GOWORK=off GOPROXY=off GOSUMDB=off go run ./lessons/079-exported-operation
```

**Baseline prediction:** In this goal’s calc subpackage define Double and its unexported helper double. The caller uses calc.Double(2): `4\n`, exit 0.

**Controlled changed case:** Change only the caller’s selector from Double to double: compile failure, nonzero exit for access to an unexported identifier across the package boundary.

**Changed-case replay:** Repeat the exact baseline command(s) above in the disposable copy after the controlled edit. Source edits and deliberate failures belong only in disposable copies, not the unchanged baseline. Capture each command’s exit status directly; do not hide failures with a successful pipeline or a later command.

**Explanation to establish:** Exported names provide a package boundary: uppercase initial letters expose an identifier subject to the language rules. The helper exists; the failure is visibility, not missing implementation. Convenience statements are pedagogical inferences from the rule, not assertions about historical design motives.

**Documentation:** Spec: Exported identifiers; Imports; Qualified identifiers. See the [reference guide](../.context/README.md) for installed documentation and source locations. Language guarantees, library contracts, installed implementation details, and single-run observations are different evidence.

**Specific boundary or evidence:** Include this lesson’s `calc/calc.go`; import it as `example.com/go-lab/lessons/079-exported-operation/calc`.

**Verification:** Read the complete example and explain its behavior. Run the baseline and controlled variation from the stated working directory; compare exact stdout, stderr, and exit status with the predictions. For an expected failure, confirm the specified compile, runtime, blocking, or race cause rather than accepting any nonzero exit. Apply source changes only in a disposable copy, then rerun the unchanged baseline. Optional exercises can be explored independently; predictions are not substitutes for observed results.
