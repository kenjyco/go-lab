# 002 · Give a value a name

**Status:** Specification. Replay requires the listed source files.

**Learning outcome:** Predict how one initializer supplies both reads of a named variable.

**Prerequisites:** [001 · Read a file and observe an expression](001-read-expression.md)

**Bounded scope:** One source file. No reassignment, short declaration, shadowing, pointers, shared storage, module, or test harness. Explore additional concepts separately.

**Source paths:** `lessons/002-name-value/main.go`. Paths are relative to the repository root. Keep each example self-contained.

**Working directory:** The repository root (or the root of a disposable replay copy).

**Baseline replay — requires the listed sources:**

```sh
GOTOOLCHAIN=local go run ./lessons/002-name-value/main.go
```

**Baseline prediction:** In the same envelope, declare `var n = 2` and print `n + n`. Standard output is exactly `4\n`; exit status 0.

**Controlled changed case:** Change only the initializer `2` to `5`. Standard output becomes exactly `10\n`; exit status 0.

**Changed-case replay:** Repeat the exact baseline command(s) above in the disposable copy after the controlled edit. Source edits and deliberate failures belong only in disposable copies, not the unchanged baseline. Capture each command’s exit status directly; do not hide failures with a successful pipeline or a later command.

**Explanation to establish:** The declaration introduces and initializes n; both occurrences read its value. Naming makes a chosen value available at multiple source locations. A declaration is not textual substitution. Convenience statements are pedagogical inferences from the rule, not assertions about historical design motives.

**Documentation:** Spec: Variable declarations; Operands. Library: fmt.Println. See the [reference guide](../.context/README.md) for installed documentation and source locations. Language guarantees, library contracts, installed implementation details, and single-run observations are different evidence.

**Specific boundary or evidence:** Verify both exact outputs and exit statuses, and explain the declaration and both reads of the named value.

**Verification:** Read the complete example and explain its behavior. Run the baseline and controlled variation from the stated working directory; compare exact stdout, stderr, and exit status with the predictions. For an expected failure, confirm the specified compile, runtime, blocking, or race cause rather than accepting any nonzero exit. Apply source changes only in a disposable copy, then rerun the unchanged baseline. Optional exercises can be explored independently; predictions are not substitutes for observed results.
