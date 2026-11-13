# 075 · Give an acquired file one closer

**Status:** Specification. Replay requires the listed source files.

**Learning outcome:** Verify an owned file closes on both normal and early ordinary return.

**Prerequisites:** [052 · Follow a copied pointer to a variable](052-pointer-copy.md); [053 · Observe the nil pointer boundary](053-nil-pointer.md); [067 · Represent failure with an error value](067-error-values.md); [068 · Read a library’s value-and-error contract](068-parse-library-error.md); [069 · Interpret Println’s result values after errors](069-printing-results.md); [070 · Preserve error identity through context](070-wrapped-error.md); [071 · Call a function stored in a variable](071-function-value.md); [072 · Observe a closure’s access to its enclosing variable](072-captured-variable.md); [073 · Predict when deferred arguments are evaluated](073-deferred-arguments.md); [074 · Order cleanup on ordinary returns](074-defer-return-order.md)

**Bounded scope:** Successful acquisition and cleanup. Keep ownership instrumentation tiny and local; no reusable resource wrapper. Explore additional concepts separately.

**Source paths:** `lessons/075-owned-file-cleanup/main.go`, `lessons/075-owned-file-cleanup/fixture.txt`. Paths are relative to the repository root. Keep each example self-contained.

**Working directory:** The repository root (or the root of a disposable replay copy).

**Baseline replay — requires the listed sources:**

```sh
GOTOOLCHAIN=local go run ./lessons/075-owned-file-cleanup/main.go
```

**Baseline prediction:** Open the supplied read-only fixture successfully and transfer ownership to a helper that defers one Close. With early=false, report `normal\n`; record close success, close-call count 1, and verify a subsequent Read is classified by errors.Is(err,os.ErrClosed). Print `close true 1\nclosed true\n`; exit 0.

**Controlled changed case:** Change only early to true: the path label is `early\n`, with the same successful single close and closed-file check; exit 0.

**Changed-case replay:** Repeat the exact baseline command(s) above in the disposable copy after the controlled edit. Source edits and deliberate failures belong only in disposable copies, not the unchanged baseline. Capture each command’s exit status directly; do not hide failures with a successful pipeline or a later command.

**Explanation to establish:** The helper is the sole closer after successful transfer. Check acquisition before registering cleanup and capture the actual Close error for verification. A retained handle may be used only to verify the closed state, never to close again. Garbage collection is not the release protocol. Convenience statements are pedagogical inferences from the rule, not assertions about historical design motives.

**Documentation:** Library: os.Open; (*os.File).Read; (*os.File).Close; os.ErrClosed; errors.Is. Sources: $GOROOT/src/os/file.go; $GOROOT/src/os/file_posix.go. See the [reference guide](../.context/README.md) for installed documentation and source locations. Language guarantees, library contracts, installed implementation details, and single-run observations are different evidence.

**Specific boundary or evidence:** Include `fixture.txt` beside main.go, containing the single line `sample`. Open it by the exact repository-relative lesson path used by the replay command; do not depend on arbitrary user files. Report deferred cleanup through a small caller-owned state value passed by pointer, using the already-known pointer and closure rules; do not introduce named return variables as hidden scaffolding.

**Verification:** Read the complete example and explain its behavior. Run the baseline and controlled variation from the stated working directory; compare exact stdout, stderr, and exit status with the predictions. For an expected failure, confirm the specified compile, runtime, blocking, or race cause rather than accepting any nonzero exit. Apply source changes only in a disposable copy, then rerun the unchanged baseline. Optional exercises can be explored independently; predictions are not substitutes for observed results.
