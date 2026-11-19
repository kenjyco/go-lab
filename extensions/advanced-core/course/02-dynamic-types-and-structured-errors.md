# Dynamic types and structured errors

The original [interface chapter](../../../course/08-defined-types-methods-and-interfaces.md) distinguishes an interface's static type from the value and type it holds. Start by asking whether a held value has one particular concrete type. Then use that distinction to explain both a type switch and a failed attempt to inspect a wrapped error.

## Does this interface hold an int?

[03-core-assert specification](../03-core-assert/README.md) · [Implementation](../03-core-assert/contract.go) · [Test and expectations](../03-core-assert/contract_test.go)

```go
	var i any = int(7)
	v, ok := i.(int)
```

**Predict.** With `int(7)` in `i`, the comma-ok form returns `7, true`. A local helper also evaluates `single = i.(int)`, then sets `completed = true`. Both assignments finish, and its recovering defer saves nil. Run the named test from the repository root.

```sh
GOTOOLCHAIN=local go test -v -count=1 -timeout=10s -run '^TestAssertionForms$' ./extensions/advanced-core/03-core-assert
```

Replace only `int(7)` with `"7"` in a disposable copy. Checking a concrete type requires an identical dynamic type. The string's spelling has no bearing on that check. Comma-ok yields the zero `int` and false. The single-result form panics before assigning to `single`. The [recovery boundary](01-panic-unwinding-and-recovery.md) is inside the helper, so the caller can inspect its initial zero, its still-false completion flag, and the recovered value. [Type assertions](https://go.dev/ref/spec#Type_assertions)

The original expectations failed. Pair the expected comma-ok result with `0, false`, the single value and completion with `0, false`, and the two recovery checks with non-nil and a successful assertion to `*runtime.TypeAssertionError`. The paired test passed. Checking the concrete failure category rules out an unrelated panic without matching a diagnostic string. [runtime.TypeAssertionError](https://pkg.go.dev/runtime@go1.27.3#TypeAssertionError)

## Which nil reaches which case?

[04-core-type-switch specification](../04-core-type-switch/README.md) · [Implementation](../04-core-type-switch/contract.go) · [Test and expectations](../04-core-type-switch/contract_test.go)

```go
	case nil:
		return result{label: "nil-interface"}
	case *Count:
		return result{label: "count-pointer", pointerNil: v == nil}
```

The previous assertion tested one type. Here `switch v := x.(type)` chooses a case and introduces a binding for that clause. In each single concrete type case `v` has that static type. This lets the string branch assign `v` to a string field and the pointer branch compare it with nil. In a nil, default, or multi-type clause, the binding keeps the guard expression's static type, here `any`. [Type switches](https://go.dev/ref/spec#Type_switches)

**Predict the three records.** The test compares all four fields in input order.

| Input held by `any` | Label | Number | Text | Pointer nil flag |
| --- | --- | --- | --- | --- |
| `int(7)` | `int` | 7 | `""` | false |
| `"go"` | `string` | 0 | `"go"` | false |
| `nil` | `nil-interface` | 0 | `""` | false |

```sh
GOTOOLCHAIN=local go test -v -count=1 -timeout=10s -run '^TestTypeSwitch$' ./extensions/advanced-core/04-core-type-switch
```

Change only the third input to `(*Count)(nil)`. It supplies a dynamic type, so the switch selects `case *Count`. Inside that case the pointer itself compares equal to nil. The original third record failed its equality check. Pair only that record with `("count-pointer", 0, "", true)` for the passing result. The test never dereferences the pointer. The default branch exists in the classifier but receives none of these inputs.

## Which error holds the failed input?

[05-core-error-detail specification](../05-core-error-detail/README.md) · [Implementation](../05-core-error-detail/contract.go) · [Test and expectations](../05-core-error-detail/contract_test.go)

In the original [error chapter](../../../course/09-variadics-and-error-contracts.md), `errors.Is` answers whether an error matches a target such as a sentinel. Here the caller needs a field, the original text that failed to parse. `strconv.Atoi("two")` returns an error whose concrete value is a non-nil `*strconv.NumError` with `Num == "two"`. The test checks that original value directly before adding context. [strconv.NumError](https://pkg.go.dev/strconv@go1.27.3#NumError) · [errors.Is](https://pkg.go.dev/errors@go1.27.3#Is)

```go
func wrapParseError(err error) error {
	return fmt.Errorf("parse: %w", err)
}
```

**Predict two inspections of the wrapper.** The direct assertion `wrapped.(*strconv.NumError)` in comma-ok form sees the outer error and returns nil, false. The test's `errors.AsType[*strconv.NumError](wrapped)` follows the wrapping relationship and returns a non-nil detail, true. The field still contains `"two"`. Run from the root.

```sh
GOTOOLCHAIN=local go test -v -count=1 -timeout=10s -run '^TestWrappedErrorDetail$' ./extensions/advanced-core/05-core-error-detail
```

`%w` gives the contextual error an unwrap relationship. `AsType`, available since Go 1.26, searches the error tree for the first match of the requested type. Change only `%w` to `%v`. Formatting still includes the underlying error's text, but the returned error has no link back to that detail. The original parse error still passes its checks and the direct wrapper assertion still misses. Only the expected extraction success and pointer state need to change, to false and nil respectively. Those two checks failed with the original expectations and passed with the paired ones. [fmt.Errorf](https://pkg.go.dev/fmt@go1.27.3#Errorf) · [errors.AsType](https://pkg.go.dev/errors@go1.27.3#AsType)

**Could two errors display the same text and give different extraction results?** Yes. The caller can reach the `Num` field through the preserved relationship. Formatting the same input into a message supplies no such relationship.

[Companion index](README.md) · [Shell setup](../../../OPERATORS-GUIDE.md)
