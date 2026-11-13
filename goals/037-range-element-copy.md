# 037 · Observe copied range element values

**Status:** Specification. Replay requires the listed source files.

**Learning outcome:** Predict why assigning a scalar range variable does not mutate an array.

**Prerequisites:** [026 · Trace a condition-only bounded loop](026-bounded-loop.md); [027 · Read the three-clause loop form](027-three-clause-loop.md); [028 · Recognize an increment statement](028-increment-statement.md); [033 · Decode one rune and its byte width](033-decode-first-rune.md); [034 · Interpret string range positions](034-string-range.md); [035 · Copy a fixed-size array](035-array-copy.md); [036 · Check an array index at runtime](036-index-bounds.md)

**Bounded scope:** One controlled body replacement; no closure capture or array-expression evaluation study. Explore additional concepts separately.

**Source paths:** `lessons/037-range-element-copy/main.go`. Paths are relative to the repository root. Keep each example self-contained.

**Working directory:** The repository root (or the root of a disposable replay copy).

**Baseline replay — requires the listed sources:**

```sh
GOTOOLCHAIN=local go run ./lessons/037-range-element-copy/main.go
```

**Baseline prediction:** Range over [2]int{2,3} with index i and element v; keep `_ = i` in the body, assign v=9, and print v. Afterward print a[0],a[1]: `9\n9\n2 3\n`, exit 0.

**Controlled changed case:** Replace only `v = 9` with `a[i] = 9`, retaining the print of v: `2\n3\n9 9\n`, exit 0. The copied v still reports the value read before that body’s write.

**Changed-case replay:** Repeat the exact baseline command(s) above in the disposable copy after the controlled edit. Source edits and deliberate failures belong only in disposable copies, not the unchanged baseline. Capture each command’s exit status directly; do not hide failures with a successful pipeline or a later command.

**Explanation to establish:** The range element variable receives a copied int. Writing by index targets array storage. No claim about references inside more complex element values is needed. Convenience statements are pedagogical inferences from the rule, not assertions about historical design motives.

**Documentation:** Spec: For statements; Assignment statements. See the [reference guide](../.context/README.md) for installed documentation and source locations. Language guarantees, library contracts, installed implementation details, and single-run observations are different evidence.

**Verification:** Read the complete example and explain its behavior. Run the baseline and controlled variation from the stated working directory; compare exact stdout, stderr, and exit status with the predictions. For an expected failure, confirm the specified compile, runtime, blocking, or race cause rather than accepting any nonzero exit. Apply source changes only in a disposable copy, then rerun the unchanged baseline. Optional exercises can be explored independently; predictions are not substitutes for observed results.
