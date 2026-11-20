# Advanced-core Go teaching companion

Choose one of these seven optional readings from the same module as the
[original Go course](../../../course/README.md). For the named tests, bring
the original course's package, assertion, and table-test skills. The last
four readings have no prerequisite within this companion.

| Reading | Central question | What to know first |
| --- | --- | --- |
| [01 · Panic unwinding and recovery](01-panic-unwinding-and-recovery.md) | Which defers run during panic, and where can execution continue? | Error returns, closures, defer order, and joins. Read unwinding before comparing direct and indirect recovery. |
| [02 · Dynamic types and structured errors](02-dynamic-types-and-structured-errors.md) | What can an assertion, a type switch, and `errors.AsType` each discover? | Panic unwinding from reading 1, interface payloads, typed nil, wrapped errors, and generic calls. Start with assertions before either of the other experiments. |
| [03 · Reading and copying streams](03-reading-and-copying-streams.md) | How do byte counts and errors describe a short read or a partial copy? | Bytes, slice storage, interfaces, and error results. Trace the reader before `io.Copy`. |
| [04 · Loop variable bindings](04-loop-variable-bindings.md) | Which variable does a closure read after a loop ends? | Scope, array range, append, and closures. |
| [05 · Embedded methods and interfaces](05-embedded-methods-and-interfaces.md) | Which promoted methods let the outer type satisfy an interface? | Struct and pointer copying, method sets, and addressable calls. |
| [06 · Package initialization](06-package-initialization.md) | Why can the second declared variable initialize first? | Function results, type declarations, package files, imports, and exports. |
| [07 · Derived contexts and deadlines](07-derived-contexts-and-deadlines.md) | What happens to a child when its parent is canceled or already expired? | Error checks, deferred cleanup, closed-channel receives, and cancellation. |

## Replaying a prediction

Run each command at the repository root containing [go.mod](../../../go.mod). The commands select the local toolchain using POSIX shell syntax. The recorded runs used Go 1.27.3 on darwin/arm64. For a named test, look for its own `RUN` and `PASS` markers and exit status 0. An empty selection can also exit successfully. The initialization chapter observes stdout from a new program process. [Shell setup and toolchain](../../../OPERATORS-GUIDE.md)

Use a disposable checkout for a chapter's variation. First run the unchanged baseline. Change only the indicated input or operation and inspect the result with the original expectation still in place. Where the chapter pairs the change with new expected values, rerun with exactly those expectations. Finally repeat the untouched baseline in its original checkout. A compiler rejection, a test assertion mismatch, and successful execution with changed stdout answer different questions. [Create a disposable practice checkout](../../../course/README.md#create-a-disposable-practice-checkout)
