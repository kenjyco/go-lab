# 052 · Follow a copied pointer to a variable

**Status:** Specification. Replay requires the listed source files.

**Learning outcome:** Trace address-taking, pointer copying, and dereference assignment.

**Prerequisites:** [013 · Separate a copied value from its original binding](013-assign-copied-value.md); [050 · Copy an integer struct field](050-struct-field-copy.md); [051 · Trace a copied slice field](051-struct-reference-field.md)

**Bounded scope:** No address arithmetic, printed addresses, or stack/heap claims. Explore additional concepts separately.

**Source paths:** `lessons/052-pointer-copy/main.go`. Paths are relative to the repository root. Keep each example self-contained.

**Working directory:** The repository root (or the root of a disposable replay copy).

**Baseline replay — requires the listed sources:**

```sh
GOTOOLCHAIN=local go run ./lessons/052-pointer-copy/main.go
```

**Baseline prediction:** n=2; p=&n; q=p; *q=9; print n,*p: `9 9\n`, exit 0.

**Controlled changed case:** Change only the dereference assignment value to 8: `8 8\n`, exit 0.

**Changed-case replay:** Repeat the exact baseline command(s) above in the disposable copy after the controlled edit. Source edits and deliberate failures belong only in disposable copies, not the unchanged baseline. Capture each command’s exit status directly; do not hide failures with a successful pipeline or a later command.

**Explanation to establish:** & obtains the address of a variable; * accesses the pointed-to variable. p and q have type *int and copying the pointer preserves that target. Convenience statements are pedagogical inferences from the rule, not assertions about historical design motives.

**Documentation:** Spec: Pointer types; Address operators; Assignment statements. See the [reference guide](../.context/README.md) for installed documentation and source locations. Language guarantees, library contracts, installed implementation details, and single-run observations are different evidence.

**Verification:** Read the complete example and explain its behavior. Run the baseline and controlled variation from the stated working directory; compare exact stdout, stderr, and exit status with the predictions. For an expected failure, confirm the specified compile, runtime, blocking, or race cause rather than accepting any nonzero exit. Apply source changes only in a disposable copy, then rerun the unchanged baseline. Optional exercises can be explored independently; predictions are not substitutes for observed results.
