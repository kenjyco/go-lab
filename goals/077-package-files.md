# 077 · Select files belonging to one package

**Status:** Specification. Replay requires the listed source files.

**Learning outcome:** Explain why an explicitly selected file set must contain a referenced helper.

**Prerequisites:** [019 · Define a function with an input and result](019-function-result.md); [029 · Preserve a result with an executable example](029-executable-example.md); [057 · Distinguish a type definition from an alias](057-defined-type-alias.md); [058 · Receive a value in a method](058-value-receiver.md); [059 · Mutate through a pointer receiver](059-pointer-receiver.md); [060 · Match a method set to an interface requirement](060-interface-method-set.md); [061 · Separate call convenience from interface satisfaction](061-addressable-method-call.md); [062 · Trace an interface’s dynamic value](062-interface-payload.md); [063 · Distinguish nil interfaces from typed nil payloads](063-typed-nil-interface.md); [064 · Read a variadic function’s slice parameter](064-variadic-parameter.md); [065 · Expand a slice into a variadic call](065-slice-expansion.md); [066 · Interpret mixed values in an any variadic parameter](066-any-arguments.md); [067 · Represent failure with an error value](067-error-values.md); [068 · Read a library’s value-and-error contract](068-parse-library-error.md); [069 · Interpret Println’s result values after errors](069-printing-results.md); [070 · Preserve error identity through context](070-wrapped-error.md)

**Bounded scope:** No module or second package yet. Explore additional concepts separately.

**Source paths:** `lessons/077-package-files/main.go`, `lessons/077-package-files/helper.go`. Paths are relative to the repository root. Keep each example self-contained.

**Working directory:** The repository root (or the root of a disposable replay copy).

**Baseline replay — requires the listed sources:**

```sh
GOTOOLCHAIN=local go run ./lessons/077-package-files/main.go ./lessons/077-package-files/helper.go
```

**Baseline prediction:** main.go calls double(2); helper.go defines double in the same package main. Run both explicit files: `4\n`, exit 0.

**Controlled changed case:** Change only the command’s selected files by omitting helper.go: compile failure, nonzero exit because double is undefined in the selected file set.

**Changed-case replay:** Use this changed command in the disposable copy:

```sh
GOTOOLCHAIN=local go run ./lessons/077-package-files/main.go
```

Source edits and deliberate failures belong only in disposable copies, not the unchanged baseline. Capture each command’s exit status directly; do not hide failures with a successful pipeline or a later command.

**Explanation to establish:** Files with the same package clause form a compilation unit when selected together. An explicit filename command does not automatically include neighboring files. Convenience statements are pedagogical inferences from the rule, not assertions about historical design motives.

**Documentation:** Spec: Package clauses; Program initialization. Tool: go help packages; go help run. See the [reference guide](../.context/README.md) for installed documentation and source locations. Language guarantees, library contracts, installed implementation details, and single-run observations are different evidence.

**Verification:** Read the complete example and explain its behavior. Run the baseline and controlled variation from the stated working directory; compare exact stdout, stderr, and exit status with the predictions. For an expected failure, confirm the specified compile, runtime, blocking, or race cause rather than accepting any nonzero exit. Apply source changes only in a disposable copy, then rerun the unchanged baseline. Optional exercises can be explored independently; predictions are not substitutes for observed results.
