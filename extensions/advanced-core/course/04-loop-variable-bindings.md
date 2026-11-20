# Loop variable bindings

Which variable will a function read if its body runs only after the loop ends? In the original course, a [nested declaration](../../../course/03-bindings-scope-and-syntax.md) can shadow an outer name, a [range value](../../../course/06-arrays-slices-and-backing-storage.md) can be copied from an array, and a [closure](../../../course/10-functions-defer-and-file-ownership.md) can still read a variable after its value changes. Here the range expression is a slice. Each iteration copies an integer from that slice before the closure captures its variable.

[Closures over range variables](../08-core-loop-binding/contract.go) · [`TestLoopBindings`](../08-core-loop-binding/contract_test.go)

```go
	values := []int{2, 5}
	var v int
	_ = v
	var readers []func() int
	for _, v := range values {
		readers = append(readers, func() int { return v })
	}
	return []int{readers[0](), readers[1]()}
```

**Predict before running.** Two iterations read 2 and 5. Appending the function values does not execute either body. Identify what `v` denotes in each body, then predict the two calls in the return statement.

| Range header | First closure reads | Second closure reads | Result after the loop |
| --- | --- | --- | --- |
| `for _, v := range values` | First iteration's variable, holding 2 | Second iteration's variable, holding 5 | `[2, 5]` |
| `for _, v = range values` | Outer variable, last assigned 5 | Same outer variable | `[5, 5]` |

Run the first row from the repository root.

```sh
GOTOOLCHAIN=local go test -v -count=1 -timeout=10s -run '^TestLoopBindings$' ./extensions/advanced-core/08-core-loop-binding
```

The module declares `go 1.27.0`. Under the Go 1.22-and-later range rule, `:=` declares a distinct variable for each iteration. Each closure keeps access to its own iteration's variable. The separate `var v int` outside the loop stays in scope for an assignment version of the header. The blank assignment `_ = v` marks that outer declaration as used even in the baseline. [Range clauses](https://go.dev/ref/spec#For_range) · [Function literals](https://go.dev/ref/spec#Function_literals) · [Module declaration](../../../go.mod)

**Change one token in a disposable copy.** Replace only the header's `:=` with `=`. Each iteration now assigns its element to the preexisting outer variable. By the time either function runs, the second assignment has already happened. The unchanged test reported `[5 5]` where it expected `[2 5]`. Pair only the expected slice with `[]int{5, 5}`. The paired test and the unchanged baseline recheck passed.

**Did either closure change the source slice?** Each body simply returns the integer in its captured variable. The source elements remain 2 and 5. Moving a call into the loop would change *when* it reads and would no longer isolate the effect of the header. This example runs sequentially in one goroutine.

[Companion index](README.md) · [Shell setup](../../../OPERATORS-GUIDE.md)
