# 078 · Import a second local package in one module

**Status:** Specification. Replay requires the listed source files.

**Learning outcome:** Connect a local import path to a module root and package directory.

**Prerequisites:** [077 · Select files belonging to one package](077-package-files.md)

**Bounded scope:** Before creating go.mod, check that no module already exists; resolve any mismatch instead of creating another module. Explore additional concepts separately.

**Source paths:** `lessons/078-local-module/main.go`, `lessons/078-local-module/calc/calc.go`, `go.mod`. Paths are relative to the repository root. Keep each example self-contained.

**Working directory:** The repository root (or the root of a disposable replay copy).

**Baseline replay — requires the listed sources:**

```sh
GOTOOLCHAIN=local GOWORK=off GOPROXY=off GOSUMDB=off go run ./lessons/078-local-module
```

**Baseline prediction:** Create the one root go.mod with module example.com/go-lab and go 1.27.0. This goal’s package main imports its own calc subpackage, calls calc.Double(2), and prints `4\n`, exit 0 under the package command.

**Controlled changed case:** Change only the import’s module prefix from example.com/go-lab to example.com/not-this-lab. With module downloads disabled, package resolution fails, nonzero exit; no successful program output.

**Changed-case replay:** Repeat the exact baseline command(s) above in the disposable copy after the controlled edit. Source edits and deliberate failures belong only in disposable copies, not the unchanged baseline. Capture each command’s exit status directly; do not hide failures with a successful pipeline or a later command.

**Explanation to establish:** The module path plus the subdirectory determines the import path; the package clause determines the source qualifier. A package-oriented command now selects files by directory. Introduce only one local module and no external dependencies. Convenience statements are pedagogical inferences from the rule, not assertions about historical design motives.

**Documentation:** Tool: go help mod init; go help modules; go help packages. Spec: Imports; Package clauses. See the [reference guide](../.context/README.md) for installed documentation and source locations. Language guarantees, library contracts, installed implementation details, and single-run observations are different evidence.

**Specific boundary or evidence:** Additional future paths: root `go.mod` and this lesson’s `calc/calc.go`. Use the exact import `example.com/go-lab/lessons/078-local-module/calc`. Earlier explicit-file commands remain the recorded replay commands.

**Verification:** Read the complete example and explain its behavior. Run the baseline and controlled variation from the stated working directory; compare exact stdout, stderr, and exit status with the predictions. For an expected failure, confirm the specified compile, runtime, blocking, or race cause rather than accepting any nonzero exit. Apply source changes only in a disposable copy, then rerun the unchanged baseline. Optional exercises can be explored independently; predictions are not substitutes for observed results.
