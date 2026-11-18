package corecontract

import (
	"context"
	"time"
)

func canceledParent() (context.Context, context.CancelFunc) {
	parent, cancel := context.WithCancel(context.Background())
	cancel()
	return parent, cancel
}

func expiredParent() (context.Context, context.CancelFunc) {
	return context.WithDeadline(context.Background(), time.Time{})
}
