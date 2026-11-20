# Advanced core Go

Choose a question from the [seven-reading teaching companion](course/README.md).
These optional readings extend the [original 17-chapter course](../../course/README.md)
with eleven small experiments. Each reading links the code to a prediction,
the command that checks it, and one change to try in a disposable copy.

For panic and recovery, bring your understanding of deferred calls and joins.
Unwinding prepares you for a failed type assertion. Assertions in turn help
explain type switches and structured errors. For I/O, start with a reader's
byte count and error before tracing a copy to its destination. Loop bindings,
embedded methods, package initialization, and derived contexts can each be
read independently. The companion index lists the background for each.

Run from the repository root containing the shared [go.mod](../../go.mod).
The module `example.com/go-lab` declares `go 1.27.0` and uses only the
standard library. Use Go 1.27 or newer. The eleven baselines and their
controlled variations were checked with Go 1.27.3 on darwin/arm64.
For the shell setup and the distinction between a named test and a fresh
process, see the [operators guide](../../OPERATORS-GUIDE.md) and
[companion replay instructions](course/README.md#replaying-a-prediction).
