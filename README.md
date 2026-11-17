# One Language Deep — Go

Learn Go by reading small programs, predicting their behavior, and changing
one thing at a time. The [ordered goals](goals/README.md) progress from
expressions and named values to storage, interfaces, errors, concurrency,
and evidence-based design investigations.

For a connected explanation of the implemented Goals 001–106, follow the
[learner course](course/README.md). Its 17 chapters connect predictions,
source reading, controlled changes, and comprehension checks. The ordered
goal catalog remains the detailed replay reference.

For proposed follow-on experiments, see the
[advanced-core draft specifications](extensions/advanced-core/README.md).
These specifications are not implemented.

For host setup and verified run commands, see the [operators guide](OPERATORS-GUIDE.md).

Start with [Goal 001](goals/001-read-expression.md), then
[Goal 002](goals/002-name-value.md). Each specification gives prerequisites,
source paths, a replay command, a baseline prediction, one controlled
variation, and verification criteria. Source files are added as the lessons
are implemented; a specification alone is not an executable example.

Use an installed Go toolchain. The complete curriculum targets Go 1.27 or
newer and uses the standard library without external dependencies. Run
commands from this repository's root unless a goal says otherwise. The
opening lessons run by explicit filename; Goal 078 introduces the single
local module.

Try variations in disposable copies, then explain why the observations
match the language or library contract. The [learning map](.context/README.md)
shows how to navigate and find version-matched documentation.
