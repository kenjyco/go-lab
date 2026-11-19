# Advanced-core Go teaching companion

Choose a question below, predict what the program or test will observe, then follow the chapter to the source. These seven readings cover eleven implemented milestones in the same Go module as the [original 17-chapter course](../../../course/README.md). The chapter numbers suggest a reading order. The last column gives the actual dependencies *within the extension*. Each linked specification also lists its original-goal prerequisites.

| Reading | Milestone | Extension prerequisite |
| --- | --- | --- |
| [1 · Panic unwinding and recovery](01-panic-unwinding-and-recovery.md) | [Unwind](../01-core-unwind/README.md) | None |
| [1 · Panic unwinding and recovery](01-panic-unwinding-and-recovery.md) | [Recover boundary](../02-core-recover-boundary/README.md) | Unwind |
| [2 · Dynamic types and structured errors](02-dynamic-types-and-structured-errors.md) | [Assert](../03-core-assert/README.md) | Unwind |
| [2 · Dynamic types and structured errors](02-dynamic-types-and-structured-errors.md) | [Type switch](../04-core-type-switch/README.md) | Assert |
| [2 · Dynamic types and structured errors](02-dynamic-types-and-structured-errors.md) | [Error detail](../05-core-error-detail/README.md) | Assert |
| [3 · Reading and copying streams](03-reading-and-copying-streams.md) | [Read](../06-core-read/README.md) | None |
| [3 · Reading and copying streams](03-reading-and-copying-streams.md) | [Copy](../07-core-copy/README.md) | Read |
| [4 · Loop variable bindings](04-loop-variable-bindings.md) | [Loop binding](../08-core-loop-binding/README.md) | None |
| [5 · Embedded methods and interfaces](05-embedded-methods-and-interfaces.md) | [Promotion](../09-core-promotion/README.md) | None |
| [6 · Package initialization](06-package-initialization.md) | [Initialization](../10-core-initialization/README.md) | None |
| [7 · Derived contexts and deadlines](07-derived-contexts-and-deadlines.md) | [Context chain](../11-core-context-chain/README.md) | None |

## Replaying a prediction

Run each command at the repository root containing [go.mod](../../../go.mod). The commands select the local toolchain using POSIX shell syntax. The recorded runs used Go 1.27.3 on darwin/arm64. For a named test, look for its own `RUN` and `PASS` markers and exit status 0. An empty selection can also exit successfully. The initialization chapter observes stdout from a new program process. [Shell setup and toolchain](../../../OPERATORS-GUIDE.md)

Use a disposable checkout for a chapter's variation. First run the unchanged baseline. Change only the indicated input or operation and inspect the result with the original expectation still in place. Where the chapter pairs the change with new expected values, rerun with exactly those expectations. Finally repeat the untouched baseline in its original checkout. A compiler rejection, a test assertion mismatch, and successful execution with changed stdout answer different questions. [Create a disposable practice checkout](../../../course/README.md#create-a-disposable-practice-checkout) · [Milestone specifications and prerequisite map](../README.md)
