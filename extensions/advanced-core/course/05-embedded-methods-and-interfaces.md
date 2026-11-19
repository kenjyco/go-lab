# Embedded methods and interfaces

The original [method-set examples](../../../course/08-defined-types-methods-and-interfaces.md) show why a pointer receiver matters at an interface assignment. What happens when the method is declared on an embedded field and the assignment uses the *outer* struct?

[09-core-promotion specification](../09-core-promotion/README.md) · [Implementation](../09-core-promotion/contract.go) · [Test and expectations](../09-core-promotion/contract_test.go)

```go
type ValueOuter struct {
	Counter
}

type PointerOuter struct {
	*Counter
}
```

`Counter.Value` reads `N` through a value receiver. `(*Counter).Inc` increments `N` through a pointer receiver. Embedding lets the outer selector reach those methods through the field. For a unique promoted method, the embedded field's type and the outer type together determine membership. [Struct types](https://go.dev/ref/spec#Struct_types) · [Method sets](https://go.dev/ref/spec#Method_sets)

**Predict which assignments compile.** Read across each row before looking at the test's explicit interface initializers.

| Assigned type | Implements `interface{ Value() int }` | Implements `interface{ Inc() }` |
| --- | --- | --- |
| `ValueOuter` | Yes | No |
| `*ValueOuter` | Yes | Yes |
| `PointerOuter` | Yes | Yes |
| `*PointerOuter` | Yes | Yes |

With an embedded value, the pointer to the outer struct gains the promoted pointer-receiver method. With an embedded pointer, even a copy of the outer value carries the pointer needed to reach the counter. The specimen initializes that pointer to a real counter.

**Predict the runtime checks.** The two outer structs start with distinct counters at 2. All four reader assignments yield 2 before mutation. The test calls `Inc` once through the interface containing `&outer` and once through the interface containing `pointed`. It also checks at compile time that `&pointed` implements the increment interface. After the two calls, each original counter's promoted `N` and `Value()` read 3. Run from the repository root.

```sh
GOTOOLCHAIN=local go test -v -count=1 -timeout=10s -run '^TestPromotedMethods$' ./extensions/advanced-core/09-core-promotion
```

**Remove one address operator in a disposable copy.** In `var incrementer interface{ Inc() } = &outer` change only the initializer to `outer`. The compiler rejects the assignment because `ValueOuter` lacks `Inc` in its method set. The command failed before `TestPromotedMethods` ran. No expected integer or test assertion changes for this variation. The unchanged baseline recheck ran the test and passed. Use the missing-method reason as evidence, since diagnostic wording and line numbers can vary.

**Why could a direct `outer.Inc()` call be legal on that same variable?** For a call on an addressable variable, Go can take its address to reach a pointer method. Interface assignment checks the type of the expression supplied. It performs no corresponding address-taking. Also notice that the test reads the original `outer` after mutation. The earlier reader interface initialized with `outer` holds a struct copy whose embedded integer was 2. [Calls](https://go.dev/ref/spec#Calls)

[Companion index](README.md) · [Shell setup](../../../OPERATORS-GUIDE.md)
