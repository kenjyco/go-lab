# Ordered learning goals

These 108 specifications define a progression of small, focused examples.
Read in numeric order and follow each goal's prerequisite links. A source
path describes an example to implement; replay commands require those
files to exist. Each goal supplies a baseline, one controlled variation,
expected results, an explanation, and verification criteria.

Keep negative cases distinct: compile rejection, runtime panic, assertion
failure, bounded blocking, and race diagnostics are different observations.
A paired expected value changes only when the specified input probe
changes; regression checks retain their original oracle. Use disposable
copies for changed cases and recheck the unchanged baseline.

The initial execution envelope is introduced gradually. Go executable
programs exist from Goal 001; executable `Example` tests begin at Goal 029;
the full `testing.T` API begins at Goal 080. The single local module is
introduced at Goal 078. Earlier explicit-file replay commands remain valid.
Each lesson is self-contained; avoid a shared teaching framework.

Goals 107–108 reserve conditional investigations. Choosing structures,
components, and exact policies requires verified earlier results and a
reviewed concrete protocol. The illustrative ring buffer and pipeline are
not preselected implementations. Explore new concepts separately.

See the [repository entry point](../README.md) and
[reference map](../.context/README.md) for setup and installed documentation.

| Goal | Learning outcome |
| --- | --- |
| [001 · Read a file and observe an expression](001-read-expression.md) | Locate an expression in a source file and predict its printed value. |
| [002 · Give a value a name](002-name-value.md) | Predict how one initializer supplies both reads of a named variable. |
| [003 · Combine string literals](003-concatenate-strings.md) | Predict string concatenation from its operands. |
| [004 · Observe a boolean comparison](004-compare-values.md) | Predict the boolean value produced by a comparison. |
| [005 · Distinguish integer and floating division](005-divide-literals.md) | Predict division from the kinds of its numeric operands. |
| [006 · Give a variable an explicit type](006-explicit-variable-types.md) | Explain why a declared type accepts one initializer and rejects another. |
| [007 · Observe a literal initializer’s default type](007-default-variable-type.md) | Identify the default type selected for an untyped initializer. |
| [008 · Separate constants from stored variables](008-constant-computation.md) | Distinguish exact constant computation from a runtime variable’s representation. |
| [009 · Check a constant in its destination type](009-constant-representability.md) | Predict whether a constant fits an explicitly typed variable. |
| [010 · Retain a constant’s explicit type](010-typed-constants.md) | Distinguish a typed constant from the same untyped value. |
| [011 · Request another numeric type explicitly](011-explicit-conversion.md) | Explain how an explicit conversion resolves the preceding typed-constant mismatch. |
| [012 · Predict zero values](012-zero-values.md) | Predict type-specific values before explicit initialization. |
| [013 · Separate a copied value from its original binding](013-assign-copied-value.md) | Predict why assigning a scalar does not keep two variables connected. |
| [014 · Distinguish short declaration from assignment](014-short-declarations.md) | Recognize when := introduces a variable and when it is invalid. |
| [015 · Locate a binding’s lexical scope](015-lexical-scope.md) | Predict where a declared name can be used. |
| [016 · Distinguish a new inner binding from assignment](016-shadowed-bindings.md) | Trace two same-named variables before calling the inner one shadowing. |
| [017 · Observe standardized source layout](017-standard-layout.md) | Predict that gofmt normalizes spacing without changing this program’s result. |
| [018 · Observe a newline that changes parsing](018-semicolon-boundary.md) | Explain why not every whitespace edit preserves a valid program. |
| [019 · Define a function with an input and result](019-function-result.md) | Trace a named computation from argument to returned result. |
| [020 · Trace value assignment into a parameter](020-parameter-copy.md) | Predict why assigning an integer parameter leaves its caller’s variable unchanged. |
| [021 · Receive multiple result positions](021-multiple-results.md) | Match each returned value with its receiving variable. |
| [022 · Evaluate values before assigning multiple destinations](022-tuple-assignment.md) | Predict a two-variable swap without overwriting an input too soon. |
| [023 · Mix existing and new names in a short declaration](023-mixed-short-declaration.md) | Recognize which same-scope variable is reused by a multi-value :=. |
| [024 · Discard a result explicitly](024-discard-result.md) | Explain what the blank identifier discards while preserving result positions. |
| [025 · Choose a branch with a boolean condition](025-boolean-branch.md) | Predict which branch executes at a boundary value. |
| [026 · Trace a condition-only bounded loop](026-bounded-loop.md) | Trace initialization, condition, body, and progress through a finite loop. |
| [027 · Read the three-clause loop form](027-three-clause-loop.md) | Locate a loop’s initializer, condition, and post statement in one header. |
| [028 · Recognize an increment statement](028-increment-statement.md) | Explain the increment spelling in a familiar bounded loop. |
| [029 · Preserve a result with an executable example](029-executable-example.md) | Explain how an output expectation detects a changed computation. |
| [030 · Observe string length and indexing as bytes](030-string-bytes.md) | Predict the byte length and first indexed byte of a string. |
| [031 · Observe the string mutation boundary](031-immutable-string.md) | Distinguish reading a string byte from assigning to it. |
| [032 · Distinguish byte and rune counts](032-byte-rune-counts.md) | Predict when byte and rune counts differ for UTF-8 text. |
| [033 · Decode one rune and its byte width](033-decode-first-rune.md) | Interpret the two results of explicit UTF-8 decoding. |
| [034 · Interpret string range positions](034-string-range.md) | Predict byte offsets and decoded rune values from string range. |
| [035 · Copy a fixed-size array](035-array-copy.md) | Predict independent element writes after array assignment. |
| [036 · Check an array index at runtime](036-index-bounds.md) | Distinguish a valid element index from a runtime bounds failure. |
| [037 · Observe copied range element values](037-range-element-copy.md) | Predict why assigning a scalar range variable does not mutate an array. |
| [038 · Describe a slice’s length and capacity](038-slice-extent.md) | Predict a slice’s extent within its backing array. |
| [039 · Copy a slice descriptor independently](039-slice-descriptor-copy.md) | Predict which slice lengths change when one copied descriptor is resliced. |
| [040 · Observe shared elements through copied slices](040-slice-shared-elements.md) | Predict a shared element write without changing either slice’s extent. |
| [041 · Allocate slice storage with a chosen extent](041-make-slice.md) | Predict the zeroed storage and extent created by make for a slice. |
| [042 · Append into existing backing storage](042-append-with-capacity.md) | Predict sharing and lengths when append has enough capacity. |
| [043 · Observe append beyond capacity](043-append-new-storage.md) | Predict when append separates the old and new backing storage. |
| [044 · Distinguish nil and empty slices](044-nil-empty-slices.md) | Explain why equal zero lengths do not imply equal nil state. |
| [045 · Construct independent slice element storage](045-copy-slice-elements.md) | Predict a destination write after explicitly copying elements. |
| [046 · Distinguish a missing entry from a stored zero](046-map-presence.md) | Use a map lookup’s presence result to distinguish two zero results. |
| [047 · Trace assignment of a map value](047-map-sharing.md) | Predict when two map variables observe the same entry updates. |
| [048 · Read from a nil map](048-nil-map-read.md) | Predict a missing lookup on the zero map value. |
| [049 · Observe a nil map’s insertion boundary](049-nil-map-write.md) | Distinguish compile success from runtime failure when inserting into a nil map. |
| [050 · Copy an integer struct field](050-struct-field-copy.md) | Predict independent scalar fields after struct assignment. |
| [051 · Trace a copied slice field](051-struct-reference-field.md) | Explain a shared element inside independently copied struct values. |
| [052 · Follow a copied pointer to a variable](052-pointer-copy.md) | Trace address-taking, pointer copying, and dereference assignment. |
| [053 · Observe the nil pointer boundary](053-nil-pointer.md) | Identify a nil pointer before explaining a dereference failure. |
| [054 · Separate slice parameter rebinding from element mutation](054-slice-parameter.md) | Predict which slice parameter operation changes the caller’s observed element. |
| [055 · Separate pointer parameter rebinding from target mutation](055-pointer-parameter.md) | Predict the difference between assigning through a pointer and replacing the parameter. |
| [056 · Apply the same parameter rule to a map](056-map-parameter.md) | Trace shared map updates using the established value-passing rule. |
| [057 · Distinguish a type definition from an alias](057-defined-type-alias.md) | Predict assignment compatibility after replacing an alias with a defined type. |
| [058 · Receive a value in a method](058-value-receiver.md) | Predict a value-receiver result without treating the original receiver as mutated. |
| [059 · Mutate through a pointer receiver](059-pointer-receiver.md) | Predict an explicit pointer-receiver method’s effect on its target. |
| [060 · Match a method set to an interface requirement](060-interface-method-set.md) | Predict whether a value satisfies a narrow interface. |
| [061 · Separate call convenience from interface satisfaction](061-addressable-method-call.md) | Explain why an addressable variable can call a pointer method directly. |
| [062 · Trace an interface’s dynamic value](062-interface-payload.md) | Predict whether an interface reports an old struct field or an updated target. |
| [063 · Distinguish nil interfaces from typed nil payloads](063-typed-nil-interface.md) | Predict nil comparisons without calling a method on a nil pointer. |
| [064 · Read a variadic function’s slice parameter](064-variadic-parameter.md) | Predict how separate arguments become a variadic slice parameter. |
| [065 · Expand a slice into a variadic call](065-slice-expansion.md) | Predict why a slice needs expansion when passed to an int variadic parameter. |
| [066 · Interpret mixed values in an any variadic parameter](066-any-arguments.md) | Explain mixed argument types through ordinary interface values. |
| [067 · Represent failure with an error value](067-error-values.md) | Trace the success and failure branches of an (int,error) result. |
| [068 · Read a library’s value-and-error contract](068-parse-library-error.md) | Apply the established error-checking pattern to strconv.Atoi. |
| [069 · Interpret Println’s result values after errors](069-printing-results.md) | Explain Println’s byte count and error result on a successful output stream. |
| [070 · Preserve error identity through context](070-wrapped-error.md) | Distinguish error wrapping from textual formatting. |
| [071 · Call a function stored in a variable](071-function-value.md) | Predict invocation through a function value. |
| [072 · Observe a closure’s access to its enclosing variable](072-captured-variable.md) | Predict a captured variable’s value at call time. |
| [073 · Predict when deferred arguments are evaluated](073-deferred-arguments.md) | Distinguish argument evaluation from deferred invocation. |
| [074 · Order cleanup on ordinary returns](074-defer-return-order.md) | Predict deferred calls in reverse registration order, including early return. |
| [075 · Give an acquired file one closer](075-owned-file-cleanup.md) | Verify an owned file closes on both normal and early ordinary return. |
| [076 · Avoid cleanup when acquisition fails](076-failed-acquisition.md) | Predict whether ownership and cleanup exist after a failed open. |
| [077 · Select files belonging to one package](077-package-files.md) | Explain why an explicitly selected file set must contain a referenced helper. |
| [078 · Import a second local package in one module](078-local-module.md) | Connect a local import path to a module root and package directory. |
| [079 · Observe a package’s exported boundary](079-exported-operation.md) | Predict which existing operation another package may call. |
| [080 · Assert one repeatable property](080-test-assertion.md) | Explain how an assertion detects a regression independently of printed output. |
| [081 · Express several cases of one property](081-table-cases.md) | Read a table as several inputs and expected outputs for one operation. |
| [082 · Ask vet a concrete format question](082-static-format-check.md) | Distinguish static format checking from executing an assertion. |
| [083 · State and verify a concrete search contract](083-first-match-search.md) | Predict the earliest matching index or the absence sentinel. |
| [084 · Generalize an understood equality search](084-generic-search.md) | Explain why a type parameter is justified by the same first-match operation. |
| [085 · Check what a constraint permits](085-constraint-permission.md) | Predict whether the generic implementation may compare two parameter values. |
| [086 · Compare first-match search with slices.Index](086-library-search.md) | Judge the custom search against the standard library on identical cases. |
| [087 · Read the library’s underlying-slice constraint](087-underlying-slice-constraint.md) | Explain the separate roles of S ~[]E and E comparable in a slice constraint. |
| [088 · Measure a bounded search cost claim](088-benchmark-search.md) | Distinguish an algorithmic comparison-count prediction from measured timings. |
| [089 · Send and receive through a buffered channel](089-buffered-channel.md) | Predict a sequential send and receive when the channel has space. |
| [090 · Trace a copied channel value](090-channel-reference.md) | Predict that copied channel values refer to the same communication object. |
| [091 · Launch a goroutine using familiar buffered communication](091-goroutine-launch.md) | Recognize a go statement and predict its communicated value without claiming a join. |
| [092 · Match an unbuffered send with a receive](092-unbuffered-rendezvous.md) | Explain why an unbuffered communication needs a matching participant. |
| [093 · Establish task completion with WaitGroup](093-explicit-completion.md) | Distinguish receiving a value from waiting for all task actions to complete. |
| [094 · Verify a blocked rendezvous within a process bound](094-bounded-blocking.md) | Explain why synchronous invocation cannot reach its matching receive. |
| [095 · Read the available WaitGroup.Go simplification](095-waitgroup-go.md) | Relate the installed helper to already-understood task registration and completion. |
| [096 · Determine which buffered operation can proceed](096-select-readiness.md) | Predict a select default from channel readiness rather than source order. |
| [097 · Let one producer close and a receiver drain](097-producer-closure.md) | Predict finite channel range termination and identify the owner of closure. |
| [098 · Distinguish a sent zero from closed-and-drained](098-closed-receive.md) | Interpret the presence flag of a two-result channel receive. |
| [099 · Observe a nil channel’s disabled select case](099-nil-channel.md) | Distinguish nil, open-empty, and closed channel readiness. |
| [100 · Verify local race-enabled execution](100-race-tool-smoke.md) | Separate race-tool availability evidence from successful instrumented execution. |
| [101 · Protect a whole shared update with a mutex](101-guarded-counter.md) | Explain why locking the whole read-modify-write preserves the final count. |
| [102 · Observe an unsynchronized update under the race detector](102-race-negative.md) | Interpret a race diagnostic without predicting a racy numeric result. |
| [103 · Observe a cancellation request](103-cancellation-signal.md) | Explain a context cancellation signal without equating it with task completion. |
| [104 · Let cancellation release a blocked producer and join it](104-cancel-blocked-send.md) | Predict completion when a producer can select cancellation instead of an unbuffered send. |
| [105 · Release a producer’s owned resource before completion](105-cancel-owned-resource.md) | Verify exactly-once resource release on the producer’s cancellation path. |
| [106 · Accept the valid outcomes of simultaneous readiness](106-simultaneous-readiness.md) | Explain why a cancellation case has no automatic select priority. |
| [107 · Evaluate one structure against a simpler baseline](107-structure-evaluation.md) | Judge one evidence-selected operation by its invariant, failure case, and standard-library baseline. |
| [108 · Test a new capability from verified components](108-component-composition.md) | Explain whether composing named verified components adds a capability without conflicting assumptions. |
