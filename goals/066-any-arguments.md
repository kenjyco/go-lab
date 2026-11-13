# 066 · Interpret mixed values in an any variadic parameter

**Status:** Specification. Replay requires the listed source files.

**Learning outcome:** Explain mixed argument types through ordinary interface values.

**Prerequisites:** [062 · Trace an interface’s dynamic value](062-interface-payload.md); [064 · Read a variadic function’s slice parameter](064-variadic-parameter.md); [065 · Expand a slice into a variadic call](065-slice-expansion.md)

**Bounded scope:** No error prerequisite. Do not imply []int is assignable to []any. Explore additional concepts separately.

**Source paths:** `lessons/066-any-arguments/main.go`. Paths are relative to the repository root. Keep each example self-contained.

**Working directory:** The repository root (or the root of a disposable replay copy).

**Baseline replay — requires the listed sources:**

```sh
GOTOOLCHAIN=local go run ./lessons/066-any-arguments/main.go
```

**Baseline prediction:** Define show(xs ...any) to print each value using a range loop; call show(2,"a"): `2\na\n`, exit 0.

**Controlled changed case:** Change only the string argument to true: `2\ntrue\n`, exit 0.

**Changed-case replay:** Repeat the exact baseline command(s) above in the disposable copy after the controlled edit. Source edits and deliberate failures belong only in disposable copies, not the unchanged baseline. Capture each command’s exit status directly; do not hide failures with a successful pipeline or a later command.

**Explanation to establish:** any aliases interface{}; each supplied value has its own dynamic type and value. Relate only Println’s `a ...any` input and multiple operands to this rule. Printing stays an observation mechanism; its result values are deferred until error values in Goal 067. Convenience statements are pedagogical inferences from the rule, not assertions about historical design motives.

**Documentation:** Spec: Interface types; Passing arguments to ... parameters. Source: $GOROOT/src/builtin/builtin.go. See the [reference guide](../.context/README.md) for installed documentation and source locations. Language guarantees, library contracts, installed implementation details, and single-run observations are different evidence.

**Verification:** Read the complete example and explain its behavior. Run the baseline and controlled variation from the stated working directory; compare exact stdout, stderr, and exit status with the predictions. For an expected failure, confirm the specified compile, runtime, blocking, or race cause rather than accepting any nonzero exit. Apply source changes only in a disposable copy, then rerun the unchanged baseline. Optional exercises can be explored independently; predictions are not substitutes for observed results.
