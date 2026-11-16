# Learning and reference map

| To find | Read |
| --- | --- |
| The starting point and toolchain requirements | [Repository README](../README.md) |
| Connected explanations of the implemented programs | [Learner course](../course/README.md) |
| The complete curriculum and prerequisite order | [Ordered goals](../goals/README.md) |
| Expressions and program entry | [Goal 001](../goals/001-read-expression.md) |
| Declaration, initialization, and named values | [Goal 002](../goals/002-name-value.md) |

Each goal names its own source files. Follow prerequisite links before
trying a later goal, and keep each example focused on its stated outcome.
Goals 107–108 are conditional investigations: define and review a concrete
comparison protocol before choosing a structure or composition.

For language rules, use the Go specification installed with the toolchain.
Run `go version` and `go env GOROOT` to identify that installation. In a
shell, set `GOROOT=$(go env GOROOT)`; the language specification is
`$GOROOT/doc/go_spec.html` and the memory model is `$GOROOT/doc/go_mem.html`.
“Spec:” and “Memory model:” in a goal name sections of those documents.

For library contracts, use `go doc`, for example `go doc fmt.Println` or
`go doc sync.WaitGroup`. Source references such as `$GOROOT/src/fmt/print.go`
refer to that same installation. Use `go help` for command behavior.
If a builtin alias lookup is unavailable through `go doc`, consult the
specification and `$GOROOT/src/builtin/builtin.go`.

Distinguish language guarantees, library contracts, implementation details,
and observations from one run. Record the Go version when a conclusion
depends on the installed implementation. Exercises are optional; exact
predictions and reproducible observations make the examples useful to read
as well as run.
