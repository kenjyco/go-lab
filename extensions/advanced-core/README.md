# Advanced core Go specifications

**Draft specification — not implemented.** This separately navigable
extension contains eleven Stage B milestone drafts. It is not a runnable
or accepted extension release. All source memberships, commands, traces,
and assertions in these documents are planned; no new replay is claimed.

These small experiments extend the native language and standard-library
contracts taught in the original course. They require **Go 1.27 or newer**
and share the existing sole root [go.mod](../../go.mod):
`module example.com/go-lab`, `go 1.27.0`. Do not create a nested module.
The library reference baseline is Go 1.27.3. Language rules are checked
against that version's specification; newer documentation is not a reason
to silently change the module's semantics. `errors.AsType` requires Go 1.26;
modern range bindings require Go 1.22, both covered by the module minimum.

## Milestone drafts

The directory numbers and table order give a recommended reading order.
They do not add prerequisite dependencies between independent branches;
the stable milestone IDs and prerequisite map below remain authoritative.

| Order | Stable ID | Central question | Status |
| --- | --- | --- | --- |
| 01 | [core-unwind](01-core-unwind/README.md) | Which cleanup runs during panic, and where can execution continue? | Draft — not implemented |
| 02 | [core-recover-boundary](02-core-recover-boundary/README.md) | Why does direct deferred recovery work where an indirect helper cannot? | Draft — not implemented |
| 03 | [core-assert](03-core-assert/README.md) | How do single-result and comma-ok assertions react to a different dynamic type? | Draft — not implemented |
| 04 | [core-type-switch](04-core-type-switch/README.md) | Which case matches a nil interface versus a typed nil pointer? | Draft — not implemented |
| 05 | [core-error-detail](05-core-error-detail/README.md) | Can structured parse-error detail survive contextual wrapping? | Draft — not implemented |
| 06 | [core-read](06-core-read/README.md) | How can useful bytes survive short reads and EOF together? | Draft — not implemented |
| 07 | [core-copy](07-core-copy/README.md) | What count, destination, and error result from a partial write? | Draft — not implemented |
| 08 | [core-loop-binding](08-core-loop-binding/README.md) | Which loop binding does each delayed closure read? | Draft — not implemented |
| 09 | [core-promotion](09-core-promotion/README.md) | How does embedding affect the outer method set and interface satisfaction? | Draft — not implemented |
| 10 | [core-initialization](10-core-initialization/README.md) | How do dependencies and imports order work before main? | Draft — not implemented |
| 11 | [core-context-chain](11-core-context-chain/README.md) | What cancellation reason and deadline does a child inherit? | Draft — not implemented |

## Prerequisite map

An arrow means “read the left draft before the right draft.” Each individual
specification also links every direct original-goal prerequisite; those
prerequisites remain part of the route even when omitted from this map.

```text
core-unwind -> core-recover-boundary
core-unwind -> core-assert
core-assert -> core-type-switch
core-assert -> core-error-detail
core-read -> core-copy
core-loop-binding
core-promotion
core-initialization
core-context-chain
```

The last four branches have no extension prerequisites. There is no
artificial capstone or compulsory ordering between independent branches.
For conceptual continuity, review unwind/interface drafts together, the
two I/O drafts together, then the remaining four mechanisms independently.
These IDs form a separate extension; they do not append numbered goals
or replace any original specification.

## Read, predict, and later verify

Begin with the [repository entry point](../../README.md),
[ordered original goals](../../goals/README.md),
[accepted learner course](../../course/README.md),
[reference map](../../.context/README.md), and
[operators guide](../../OPERATORS-GUIDE.md).
The current 17-chapter course explains implemented Goals 001–106.

Each draft reserves a small future source boundary and one controlled
variation. Predictions identify their evidence category: language or
library assertions, compiler rejection, or fresh-process stdout. Source
paths in code spans are reservations, not missing navigation links.
None of the planned Go commands can verify an unimplemented milestone.
A later implementation must preserve the baseline → disposable variation →
unchanged baseline recheck, including exact test selection and any explicitly
paired oracle change. A bug is not repaired by weakening its test.

Commands start at the root containing `go.mod`. The POSIX prefixes use
`GOTOOLCHAIN=local`; other shells need their native environment syntax as
explained in the operators guide. All future examples use only the standard
library, with no services or machine-specific helpers. Language/library
contracts are distinct from diagnostic wording, timings, addresses, and
internal fast paths. Stage B portability is a specification review, not
cross-platform execution evidence.

## Original conditional boundary

[Goal 107](../../goals/107-structure-evaluation.md) and
[Goal 108](../../goals/108-component-composition.md) remain conditional and
unimplemented. Ordinary first-match search still favors `slices.Index`;
the existing benchmarks establish no new structure requirement. None of
these native-core experiments selects a queue, pipeline, composition
protocol, or replacement capstone. These drafts do not change the original
course's acceptance or claim to complete its conditional investigations.
