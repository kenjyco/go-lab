# Derived contexts and deadlines

The original [cancellation chapter](../../../course/17-cancellation-cleanup-and-ready-sets.md) uses a closed `Done` channel to observe a signal and treats worker completion as a separate event. Here there are no workers. The test asks what a *child context* reports when the parent was already canceled or its deadline has passed.

[Parent context factories](../11-core-context-chain/contract.go) · [`TestContextChain`](../11-core-context-chain/contract_test.go)

The test creates the child, owns both cancel functions, and waits for both signals:

```go
	factory := canceledParent
	parent, cancelParent := factory()
	defer cancelParent()
	child, cancelChild := context.WithCancel(parent)
	defer cancelChild()

	<-parent.Done()
	<-child.Done()

	parentErr := parent.Err()
	childErr := child.Err()
```

**Predict the baseline.** `canceledParent` derives a context from `context.Background()`, calls its cancel function, then returns both. The test derives a child with `WithCancel(parent)`. Parent cancellation propagates to derived children, including one created from an already-canceled parent. Neither operation introduced a deadline. After both receives complete, each `Err()` must be `context.Canceled` and each `Deadline()` must report presence false. The time value returned alongside false carries no promised deadline. [WithCancel](https://pkg.go.dev/context@go1.27.3#WithCancel) · [Context](https://pkg.go.dev/context@go1.27.3#Context)

Run from the repository root.

```sh
GOTOOLCHAIN=local go test -v -count=1 -timeout=10s -run '^TestContextChain$' ./extensions/advanced-core/11-core-context-chain
```

`Done` tells the test *when* the reason can be inspected. The contract allows channel closure to happen asynchronously with a cancel call. Receiving from both channels avoids an assumption about scheduling, and the test timeout bounds an unexpected wait.

**Change only the factory selection in a disposable copy.** Replace `canceledParent` on the assignment line with `expiredParent`. This factory calls `WithDeadline(context.Background(), time.Time{})`. The test checks that the host date is later than that instant before choosing either factory. The deadline has already passed, and a child created with `WithCancel` inherits that deadline. [WithDeadline](https://pkg.go.dev/context@go1.27.3#WithDeadline)

| After observing both `Done` channels | Parent and child `Err()` | Parent and child `Deadline()` |
| --- | --- | --- |
| Explicitly canceled parent | `context.Canceled` | Absent |
| Expired parent | `context.DeadlineExceeded` | Present and equal to `time.Time{}` |

The baseline expectations failed on reason and presence for both contexts. Pair only `wantErr` and `wantHasDeadline` with `context.DeadlineExceeded` and true. The existing `wantDeadline := time.Time{}` now participates in each `Time.Equal` check. The paired test and unchanged baseline recheck passed. No elapsed duration enters either expectation.

**Can cleanup overwrite the reason you just observed?** Once non-nil, `Err()` is stable. After capturing both reasons, the test explicitly calls `cancelChild()` and `cancelParent()` and compares each new `Err()` with its captured value. Calling an already-used cancel function again is safe. Both immediately registered defers still cover early returns, including cleanup of the expired parent. The caller owns both handles. Canceling a child affects that child and its descendants. Its parent keeps its own cancellation authority. [CancelFunc](https://pkg.go.dev/context@go1.27.3#CancelFunc)

[Companion index](README.md) · [Shell setup](../../../OPERATORS-GUIDE.md)
