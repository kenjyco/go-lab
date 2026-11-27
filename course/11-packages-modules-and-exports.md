# Chapter 11 — Packages, modules, and exports

[Course index](README.md) · Previous: [Functions, defer, and file ownership](10-functions-defer-and-file-ownership.md) · Next: [Testing, vet, and executable evidence](12-testing-vet-and-executable-evidence.md)

## Prerequisites and the organizing question

You should be able to read a function declaration and a call, follow an `int` argument and a return value, and recognize an import of `fmt` and a call to `fmt.Println`. The previous chapter followed responsibility across a function call: which function owns a file handle, and when does it close it? This chapter follows a different boundary: **Which declarations go into a build, how does Go find an imported package, and which names can a caller use from that package?**

All three programs ask for the same computation: double the integer `2` and print the result. What changes is how the caller reaches the function that does the work.

## Replay setup and evidence boundaries

Use Go 1.27 or newer and run every command from the repository root, the directory containing [go.mod](../go.mod). Use a [practice copy](README.md#create-a-disposable-practice-checkout) for the alternatives; apply only the indicated change and return to the baseline between alternatives. The module commands use POSIX shell syntax to set three variables just for one command: `GOWORK=off` ignores any enclosing workspace, and `GOPROXY=off` and `GOSUMDB=off` turn off the module proxy and checksum database; these programs need no external dependencies.

The observations below were recorded with Go 1.27.3; compare your own output with the excerpts after making each prediction.

## 1. Selecting files determines which declarations are available

A **package** groups Go declarations. The `package main` clause at the top of each of these files says they belong to the executable package for this build. A `go run` command that names individual `.go` files builds from those named files and then runs the program if the build succeeds. In this form, a neighboring file is not picked up just because it has the same package clause.

[077-package-files/main.go](../lessons/077-package-files/main.go)

```go
package main

import "fmt"

func main() {
	// Explicit filenames select the compilation unit; neighbors are not added.
	fmt.Println(double(2))
}
```

[077-package-files/helper.go](../lessons/077-package-files/helper.go)

```go
package main

// Files with the same package clause form one compilation unit when selected together.
func double(n int) int {
	return n + n
}
```

`main` passes `2` to `double`. The helper accepts one integer, calls that parameter `n`, and returns `n + n`. The helper is declared at package level, outside any function, so another selected file in the same package can refer to it without importing the file. See the Go specification's [Declarations and scope](https://go.dev/ref/spec#Declarations_and_scope) and the [`go run` command documentation](https://pkg.go.dev/cmd/go#hdr-Compile_and_run_Go_program).

**Predict:** With both files named, can `main` call the lowercase `double` in the other file? What line would `fmt.Println` write if the build succeeds?

```sh
go run ./lessons/077-package-files/main.go ./lessons/077-package-files/helper.go
```

Observed program stdout (exit status 0, no stderr):

```text
4
```

The build included both declarations in one package. At runtime, `n` received `2`, and the sum returned by `double` became the argument to `fmt.Println`.

Now keep both files on disk but change which ones the command names. This experiment changes the command only, not the source.

**Original command**

```sh
go run ./lessons/077-package-files/main.go ./lessons/077-package-files/helper.go
```

**Replacement command**

```sh
go run ./lessons/077-package-files/main.go
```

**Predict:** With just `main.go` named, will Go still find the declaration of `double` in `helper.go`? Will execution reach `fmt.Println`?

The replacement exited with status 1 and no program stdout. The compiler diagnostic ended with:

```text
undefined: double
```

The declaration was absent from the selected source, not missing from disk. This is a compile failure: the program never started. Naming both files again restores the declaration without any source change.

## 2. A module path locates a package; a package name qualifies its declarations

A **module** is a collection of packages rooted at a directory with a `go.mod` file. The `module` directive gives their paths a shared prefix; the `go` directive records the module's Go version requirement. Here is the root file:

[go.mod](../go.mod)

```text
module example.com/go-lab

go 1.27.0
```

A package's **import path** identifies it to the build tool. For this module's `calc` package, join the module path `example.com/go-lab` with the directory `lessons/078-local-module/calc`, relative to the module root. The resulting string looks like a web address, but it identifies a package already in this module. See the [Go Modules Reference: Module paths](https://go.dev/ref/mod#module-path).

[078-local-module/main.go](../lessons/078-local-module/main.go)

```go
package main

import (
	"fmt"

	"example.com/go-lab/lessons/078-local-module/calc"
)

// The module path plus the package directory determines the import path.
// The imported package clause supplies the qualifier calc.
// A package-oriented command selects source files by directory.
func main() {
	fmt.Println(calc.Double(2))
}
```

[078-local-module/calc/calc.go](../lessons/078-local-module/calc/calc.go)

```go
package calc

// Double returns twice n; its exported name is accessible to importing packages.
func Double(n int) int {
	return 2 * n
}
```

The parentheses after `import` group two import strings: one for the standard library's `fmt` and one for the local `calc` package. In the ordinary import shown here, with no alias before the string, the imported file's `package calc` clause supplies the name `calc` in the caller. In `calc.Double`, the dot qualifies `Double` with that package name, much as `fmt.Println` uses `fmt`. `Double` is a package-level name with an uppercase initial, so it is **exported**: code in an importing package may use it. The last segment of the import path and the declared package name match here, but it is the declaration, not the spelling of the path, that supplies the qualifier. See the specification's [Import declarations](https://go.dev/ref/spec#Import_declarations) and [Qualified identifiers](https://go.dev/ref/spec#Qualified_identifiers).

The command here names the executable's directory rather than individual files. Go selects the package's source files in that directory and follows its imports; `calc` is a separate package, not another file in `main`.

**Predict:** Which local directory should Go use for the `calc` import, and what would `2 * n` in that package pass back to `main` when `n` is `2`?

```sh
GOWORK=off GOPROXY=off GOSUMDB=off go run ./lessons/078-local-module
```

Observed program stdout (exit status 0, no stderr):

```text
4
```

Go resolved the import to the `calc` subdirectory of the lesson through the root module path. Then `main` called `calc.Double(2)` and printed the returned integer.

### Controlled change: keep the files, break the import identity

In the practice copy, replace only the import prefix. Leave the directory suffix, the call, and `go.mod` unchanged, then rerun the same package command from the root.

In [078-local-module/main.go](../lessons/078-local-module/main.go)

**Original region**

```go
	"example.com/go-lab/lessons/078-local-module/calc"
```

**Replacement region**

```go
	"example.com/not-this-lab/lessons/078-local-module/calc"
```

**Predict:** Can Go use the package in the nearby `calc` directory when the import now starts with a different module path? At what stage would any failure occur?

The command exited with status 1 and no program stdout. The relevant build diagnostic included:

```text
no required module provides package example.com/not-this-lab/lessons/078-local-module/calc
```

The build failed while resolving the import, before it could run `main`. The directory is still there, but the new path does not identify it under `example.com/go-lab`. Do not add a dependency or create a module to satisfy this deliberately wrong path; the unchanged baseline already names the local package correctly.

## 3. Finding the package does not grant access to every name

This lesson imports a different `calc` package: its path includes `079-exported-operation`, even though its package name is again `calc`. This time, the exported `Double` calls a second function, `double`, which multiplies its argument by `2`.

[079-exported-operation/main.go](../lessons/079-exported-operation/main.go)

```go
package main

import (
	"fmt"

	"example.com/go-lab/lessons/079-exported-operation/calc"
)

func main() {
	fmt.Println(calc.Double(2))
}
```

[079-exported-operation/calc/calc.go](../lessons/079-exported-operation/calc/calc.go)

```go
package calc

// Double returns twice n. Its uppercase initial makes it exported.
func Double(n int) int {
	return double(n)
}

// double exists within calc but is not accessible from another package.
func double(n int) int {
	return n * 2
}
```

For these package-level functions, the uppercase `D` makes `Double` exported and the lowercase `d` leaves `double` unexported. The rule is based on the identifier, not its comment. The [Go specification: Exported identifiers](https://go.dev/ref/spec#Exported_identifiers) explains which names can be accessed from another package. This is a package boundary, even when both packages are in the same module. The unqualified `double(n)` in `Double`'s body refers to a declaration in its own package.

**Predict:** Can the caller in `main` get a result computed by the unexported helper without naming that helper itself? Trace where `2` goes and what comes back.

```sh
GOWORK=off GOPROXY=off GOSUMDB=off go run ./lessons/079-exported-operation
```

Observed program stdout (exit status 0, no stderr):

```text
4
```

`main` called `calc.Double` with `2`. Inside `calc`, `Double` could call `double`, which returned the product to `Double`. `Double` returned it to `main`. Export rules govern which names the caller can write, not which functions may run behind an exported operation.

Try calling the helper directly from `main` in the practice copy. Change only the call site and rerun the same package command from the root.

In [079-exported-operation/main.go](../lessons/079-exported-operation/main.go)

**Original region**

```go
	fmt.Println(calc.Double(2))
```

**Replacement region**

```go
	fmt.Println(calc.double(2))
```

**Predict:** Is the package still found? If the build fails, is `double` absent as in the one-file command, or is there another reason the caller cannot name it?

The replacement exited with status 1 and no program stdout. The compiler diagnostic ended with:

```text
name double not exported by package calc
```

The import still resolves and `double` still exists in `calc`. The compiler rejects access from `main`; the baseline's call inside `calc` remains legal. Exporting `Double` makes that name available to callers; it does not by itself promise API stability, thread safety, or anything about resource ownership.

## Comprehension checks

1. A teammate points to `helper.go` on disk. Why isn't that enough to make the one-file command build?
2. In lesson 2, what locates the imported package, and what supplies each part of `calc.Double`?
3. Why would changing `go.mod` as well as the import undercut the wrong-prefix experiment?
4. In lesson 3, why can `Double` call `double` even though `main` cannot call `calc.double`? Does sharing a module change the answer?

**Answer 1.** An explicit-file command selects only the named files. `main.go` refers to a declaration in `helper.go`, which this command did not include.

**Answer 2.** The full import path locates the package using the module path and relative directory. The imported package's clause supplies `calc` for this unaliased import, and the package declares `Double` as an exported function.

**Answer 3.** A second change would no longer test whether the altered import resolves under the original module identity. In the baseline, the import and `go.mod` already agree.

**Answer 4.** `Double` and `double` are declared in the same package, so `Double` may name its helper directly. `main` belongs to a different package and cannot access the helper by a qualified name, regardless of module membership.

## Carry the distinctions forward

Before tracing a call, ask: **Which files are in the build? Does the import resolve? Is the name accessible here?** Compare your output across all three pairs: an omitted declaration, an unresolved import, and an inaccessible declaration all prevent execution, but for different reasons. Next, [Testing, vet, and executable evidence](12-testing-vet-and-executable-evidence.md) adds another distinction: a command can fail during a build or a static check, or it can build successfully and then fail a running test assertion.
