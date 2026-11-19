# Package initialization

By the time the first statement of `main` executes, this program has already printed five lines. The original [package chapter](../../../course/11-packages-modules-and-exports.md) explains how an import identifies another package and makes its exported names available. Here the import also constrains when that package's code runs.

[10-core-initialization specification](../10-core-initialization/README.md) · [Main package](../10-core-initialization/main.go) · [Seed package](../10-core-initialization/seed/seed.go)

In `seed.go` the declarations appear in this order.

```go
var A = mark("seed.A", B)
var B = mark("seed.B", 2)
```

The local `mark` prints its label and returns the integer argument. Its body reads neither package variable. The main package declares its own `mark` and initializes `M` with `mark("main.var", seed.A)`. Each package has one `init` that prints its label.

**Predict the first line.** Go selects the earliest declared package variable whose initialization dependencies are ready. Although `A` appears first, its initializer needs `B`. Therefore `B` initializes and prints first, then `A`. After its variables are ready, `seed` runs its `init`. The importing main package can then initialize `M` and run its own `init`. Only then does the program invoke `main`. [Package initialization](https://go.dev/ref/spec#Package_initialization) · [Program execution](https://go.dev/ref/spec#Program_execution)

Run from the repository root. Each invocation starts a fresh executable process, including when the build is cached.

```sh
GOTOOLCHAIN=local go run ./extensions/advanced-core/10-core-initialization
```

The baseline produced exactly these six stdout lines, each terminated by a newline, with empty stderr and exit status 0.

```text
seed.B
seed.A
seed.init
main.var
main.init
main
```

**Remove one dependency in a disposable copy.** In the initializer for `A` replace only the argument `B` with the literal `2`. Both choices supply 2, but only the first mentions `B`. With both declarations ready, `A` is now earliest. The same command produced this complete stdout with the same newline convention, empty stderr, and exit status 0.

```text
seed.A
seed.B
seed.init
main.var
main.init
main
```

The original expected output would disagree on lines one and two even though execution succeeded. Compare with the second six-line expectation for this variation. There is no test edit. A separate unchanged process reproduced the first six lines. All dependent declarations within each package occupy one file here.

**Could a test call `main()` twice to observe the two startup traces?** Each call would only execute the body that prints `main`. The package variables and `init` functions have already run in that process. A fresh process is what makes startup observable again.

[Companion index](README.md) · [Shell setup](../../../OPERATORS-GUIDE.md)
