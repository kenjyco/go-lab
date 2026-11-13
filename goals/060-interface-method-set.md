# 060 · Match a method set to an interface requirement

**Status:** Specification. Replay requires the listed source files.

**Learning outcome:** Predict whether a value satisfies a narrow interface.

**Prerequisites:** [058 · Receive a value in a method](058-value-receiver.md); [059 · Mutate through a pointer receiver](059-pointer-receiver.md)

**Bounded scope:** One-method interface only. Explore additional concepts separately.

**Source paths:** `lessons/060-interface-method-set/main.go`. Paths are relative to the repository root. Keep each example self-contained.

**Working directory:** The repository root (or the root of a disposable replay copy).

**Baseline replay — requires the listed sources:**

```sh
GOTOOLCHAIN=local go run ./lessons/060-interface-method-set/main.go
```

**Baseline prediction:** Count has pointer-receiver Inc(); assign &c to `interface{ Inc() }`, call through it, and print c.N from initial 2: `3\n`, exit 0.

**Controlled changed case:** Change only interface initialization from &c to c: compile failure, nonzero exit because Count lacks the required method in its method set.

**Changed-case replay:** Repeat the exact baseline command(s) above in the disposable copy after the controlled edit. Source edits and deliberate failures belong only in disposable copies, not the unchanged baseline. Capture each command’s exit status directly; do not hide failures with a successful pipeline or a later command.

**Explanation to establish:** An interface requirement is satisfied by a type’s method set. *Count and Count have different method sets for this pointer-receiver method. Convenience statements are pedagogical inferences from the rule, not assertions about historical design motives.

**Documentation:** Spec: Interface types; Method sets; Implementing an interface. See the [reference guide](../.context/README.md) for installed documentation and source locations. Language guarantees, library contracts, installed implementation details, and single-run observations are different evidence.

**Verification:** Read the complete example and explain its behavior. Run the baseline and controlled variation from the stated working directory; compare exact stdout, stderr, and exit status with the predictions. For an expected failure, confirm the specified compile, runtime, blocking, or race cause rather than accepting any nonzero exit. Apply source changes only in a disposable copy, then rerun the unchanged baseline. Optional exercises can be explored independently; predictions are not substitutes for observed results.
