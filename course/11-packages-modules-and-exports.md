# Chapter 11 — Packages, modules, and exports

[Course index](README.md) · Previous: [Functions, defer, and file ownership](10-functions-defer-and-file-ownership.md) · Next: [Testing, vet, and executable evidence](12-testing-vet-and-executable-evidence.md)

## Prerequisites and the organizing question

You should be comfortable following a function call, reading an import of `fmt`, and distinguishing a declaration from a call. The previous chapter traced execution and resource ownership within small programs. Here we change the organizational boundary: **which declarations belong to the program being built, where does an import lead, and which declarations may a caller use?**

Goals 077–079 deliberately keep the computation constant: double 2 and print 4. That lets us study organization without confusing a changed arithmetic result with a changed build boundary. We will separate five things often collapsed into “the package”: selected source files, their package declarations, the root module path, a package's import path, and an exported identifier.

The route follows [Goal 077](../goals/077-package-files.md) and its [main](../lessons/077-package-files/main.go)/[helper](../lessons/077-package-files/helper.go), then [Goal 078](../goals/078-local-module.md) and its [caller](../lessons/078-local-module/main.go)/[calc package](../lessons/078-local-module/calc/calc.go), and finally [Goal 079](../goals/079-exported-operation.md) and its [caller](../lessons/079-exported-operation/main.go)/[calc package](../lessons/079-exported-operation/calc/calc.go).

## Replay setup and evidence boundaries

Start every command at the **repository root**, including commands in disposable copies. Use installed **Go 1.27 or newer**, consistent with the existing root [go.mod](../go.mod). `GOTOOLCHAIN=local` selects the installed toolchain rather than an automatic download. Environment prefixes below use POSIX shell notation; other shells require their own syntax for setting the same variables.

For the module lessons, `GOWORK=off` excludes an enclosing workspace, while `GOPROXY=off` and `GOSUMDB=off` keep these commands from relying on module downloads or checksum-service access. These examples need no external dependencies. Do not create another module or install anything: Goal 078's module setup is already present in this repository.

Predict before running. Keep the baseline unchanged. Every controlled variant belongs in a **disposable copy**; apply only the stated change, run the stated command, inspect stdout, stderr, and exit status directly, and then rerun the unchanged baseline. Do not combine variants or conceal a failing command behind a successful pipeline.

These are finite, nonblocking `go run` programs: no external timeout or test selector is needed. Each baseline below prints exactly `4` followed by a newline, exits 0, and has empty stderr. The controlled failures occur before program execution. They are not vet rejections, test assertion failures, panics, blocking, or race reports. Diagnostic paths and line numbers can vary; we will identify causes rather than promise portable full diagnostic strings.

## 1. Selecting files determines which declarations are available

Open [Goal 077](../goals/077-package-files.md), [main.go](../lessons/077-package-files/main.go), and [helper.go](../lessons/077-package-files/helper.go). Both files declare `package main`. The caller contains this extract:

```go
	fmt.Println(double(2))
```

The helper contains this extract:

```go
func double(n int) int {
	return n + n
}
```

The function declaration is not inside `main`, and `main.go` does not import `helper.go`. Instead, selected files with the same package clause contribute declarations to one package compilation unit. File separation does not itself create a package boundary.

**Predict:** if both files are selected, can the caller refer to the lowercase name `double` declared in the other file?

```sh
GOTOOLCHAIN=local go run ./lessons/077-package-files/main.go ./lessons/077-package-files/helper.go
```

Expected stdout:

```text
4
```

Trace the build before tracing execution. First, the command explicitly supplies two files. Both belong to `package main`, and together they provide the caller and `double`. Once the program builds, `main` calls `double(2)`, the parameter receives 2, `n + n` returns 4, and `fmt.Println` prints it. The lowercase spelling is permitted here because the caller and declaration are in the same package.

Now isolate **file selection**, without editing any source. In a disposable copy, omit only `helper.go` from the command:

```sh
GOTOOLCHAIN=local go run ./lessons/077-package-files/main.go
```

**Predict before observing:** will the tool find the neighboring file automatically, or does the selected file set lack a required declaration?

The result is a **compile failure**, nonzero exit, and no program stdout. The relevant diagnostic reports `double` as undefined. The file still exists on disk; the explicit-file command did not select it. Nothing reached the call to `fmt.Println`.

This distinction matters when debugging: “the function exists in this directory” is weaker than “the function's declaration is in this build.” The controlled command changes only the selected set, so it does not test arithmetic, visibility across packages, or module resolution. Rerunning the two-file baseline restores the successful result without repairing any source. That is precisely the boundary established by [077's specification](../goals/077-package-files.md) and [its helper declaration](../lessons/077-package-files/helper.go).

## 2. A module path locates a package; a package name qualifies its declarations

[Goal 078](../goals/078-local-module.md) moves from two files in one package to two packages in one module. Inspect the existing [go.mod](../go.mod):

```text
module example.com/go-lab

go 1.27.0
```

The module path is a prefix used to identify packages in this module. It is not a package clause, a local variable, or a request to retrieve this lesson from a website. For the local `calc` package, append the directory relative to the module root:

```text
example.com/go-lab + /lessons/078-local-module/calc
= example.com/go-lab/lessons/078-local-module/calc
```

That is the import string in [the caller](../lessons/078-local-module/main.go). Import extract:

```go
	"example.com/go-lab/lessons/078-local-module/calc"
```

The imported [calc.go](../lessons/078-local-module/calc/calc.go) declares `package calc`. With this ordinary, unaliased import, that package name supplies the qualifier in the caller's extract:

```go
	fmt.Println(calc.Double(2))
```

Keep two questions separate. **Where is the package?** The import path, interpreted using the module, answers that. **What name does this source use to qualify its exported declarations?** Here the imported package's declaration supplies `calc`. The final path component and package name happen to match; their roles remain different.

**Predict:** does the following command explicitly list every file, as 077 did?

```sh
GOTOOLCHAIN=local GOWORK=off GOPROXY=off GOSUMDB=off go run ./lessons/078-local-module
```

It does not: this is a **package-oriented directory command**. The tool selects the package's source files by directory and resolves its imports. Expected stdout is:

```text
4
```

The worked trace now has an extra build step. The directory identifies the executable package. Its import identifies another package under the root module. That package provides `Double`; the caller invokes it with 2, and `Double` returns `2 * n`, producing 4. Unlike 077, the helper is reached through an import and a qualified name, not by adding its file to the caller's explicit file list.

### Controlled change: keep the files, break the import identity

In a disposable copy, make this **disposable hypothetical edit** to [078's caller](../lessons/078-local-module/main.go): change only the import's module prefix from `example.com/go-lab` to `example.com/not-this-lab`. Leave the suffix `/lessons/078-local-module/calc`, the package declaration, and the call unchanged. Repeat the exact 078 baseline command above.

**Predict:** does having a nearby `calc` directory compensate for the wrong prefix?

No. Package resolution fails with nonzero exit and no successful program output. The relevant diagnostic says that no required module provides the changed import path. This is an import-resolution/build failure, not an execution-time failure in `Double`. The root module still identifies itself as `example.com/go-lab`; the altered import no longer names that local package through this module.

Do not follow a diagnostic suggestion to add a dependency. [Goal 078](../goals/078-local-module.md) intentionally changes only import identity and disables downloads; installing something would defeat the experiment. The unchanged baseline succeeding again demonstrates that neither the local implementation nor the root module needed repair.

## 3. Finding the package does not grant access to every name

[Goal 079](../goals/079-exported-operation.md) reuses the same root module but imports its own [calc package](../lessons/079-exported-operation/calc/calc.go). This package exposes one operation and keeps its helper unexported. Function extracts:

```go
func Double(n int) int {
	return double(n)
}
```

```go
func double(n int) int {
	return n * 2
}
```

The [caller](../lessons/079-exported-operation/main.go) uses `calc.Double(2)`. For these package-level functions, the uppercase initial in `Double` makes it exported; the lowercase initial in `double` leaves it accessible within `calc`, not through another package's selector. A comment describing an operation does not export it, and sharing a module does not remove the package boundary.

**Predict:** is it legal for the exported function's body to call the unexported helper?

```sh
GOTOOLCHAIN=local GOWORK=off GOPROXY=off GOSUMDB=off go run ./lessons/079-exported-operation
```

Expected stdout:

```text
4
```

Trace the boundary crossings: `main` calls exported `calc.Double`; execution inside `calc` calls its own `double`; that helper returns 4; the result returns through `Double` to `main`, which prints it. The external caller need not have direct access to every implementation step used by the exported operation.

For the controlled variant, make one **disposable hypothetical edit** in the caller: change only `calc.Double(2)` to `calc.double(2)`. Keep both declarations and the import unchanged. Repeat the exact 079 baseline command.

**Predict:** is this the same cause as 077's missing helper?

No. This variant produces a **compile failure**, nonzero exit, and no program stdout because `double` is not exported by package `calc`. The helper exists in the imported package; access from the caller is prohibited. In 077, `double` was absent from the selected compilation unit. In 079, it is present behind another package's visibility boundary. The identical lowercase spelling does not imply an identical failure mechanism.

This experiment establishes an access rule, not a claim that lowercase functions cannot execute. The baseline executes precisely that helper through `Double`. Nor does exporting an operation prove anything about API stability, thread safety, or resource ownership; those require separate contracts. Here the small surface merely lets callers use an operation without directly naming its helper, as shown by [079's source](../lessons/079-exported-operation/calc/calc.go) and [specification](../goals/079-exported-operation.md).

## Comprehension checks

1. **Why does 077's one-file command fail even beside `helper.go`?** The explicit-file command selects only the named file. The required declaration is therefore absent, despite being on disk. Compare [077 main](../lessons/077-package-files/main.go), [helper](../lessons/077-package-files/helper.go), and [goal](../goals/077-package-files.md). Source existence and build inclusion are different facts.
2. **What supplies the two parts of `calc.Double` in 078?** The imported package declares the name `calc`, which supplies the ordinary import qualifier; that package declares exported function `Double`. The full import path locates the package but is not written as the expression qualifier. Check [caller](../lessons/078-local-module/main.go), [package](../lessons/078-local-module/calc/calc.go), and [Goal 078](../goals/078-local-module.md).
3. **Why not change `go.mod` when the wrong-prefix variant fails?** That would introduce a second change and stop testing whether the original module resolves the altered import. The existing [module](../go.mod), [caller](../lessons/078-local-module/main.go), and [078 specification](../goals/078-local-module.md) already agree in the baseline. Only the disposable import is intentionally wrong.
4. **Can the 079 caller invoke `double` because both packages share a module?** No. The export boundary is a package boundary, not a module-wide permission. The [calc implementation](../lessons/079-exported-operation/calc/calc.go) may call its own helper, while the [caller](../lessons/079-exported-operation/main.go) must use `Double`; [Goal 079](../goals/079-exported-operation.md) isolates that distinction.

## Carry the distinctions forward

Ask these questions in order: **Which files were selected? Which package is being imported? Is the requested name exported?** All three baselines print the same result, but their controlled failures reveal different preconditions for reaching execution. Next, [Testing, vet, and executable evidence](12-testing-vet-and-executable-evidence.md) separates successful builds, test assertions, and static checks so that “the command failed” becomes a precise claim rather than a diagnosis.
