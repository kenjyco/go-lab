package corecontract

import (
	"context"
	"testing"
	"time"
)

func TestContextChain(t *testing.T) {
	if !time.Now().After(time.Time{}) {
		t.Fatal("unmet date precondition: host time must be after time.Time{}")
	}

	factory := canceledParent
	parent, cancelParent := factory()
	defer cancelParent()
	child, cancelChild := context.WithCancel(parent)
	defer cancelChild()

	<-parent.Done()
	<-child.Done()

	parentErr := parent.Err()
	childErr := child.Err()
	parentDeadline, parentHasDeadline := parent.Deadline()
	childDeadline, childHasDeadline := child.Deadline()

	wantErr := context.Canceled
	wantHasDeadline := false
	wantDeadline := time.Time{}

	for _, observed := range []struct {
		name        string
		err         error
		deadline    time.Time
		hasDeadline bool
	}{
		{"parent", parentErr, parentDeadline, parentHasDeadline},
		{"child", childErr, childDeadline, childHasDeadline},
	} {
		if observed.err != wantErr {
			t.Errorf("%s Err() = %v; want %v", observed.name, observed.err, wantErr)
		}
		if observed.hasDeadline != wantHasDeadline {
			t.Errorf("%s Deadline() presence = %t; want %t", observed.name, observed.hasDeadline, wantHasDeadline)
		}
		if observed.hasDeadline && wantHasDeadline && !observed.deadline.Equal(wantDeadline) {
			t.Errorf("%s Deadline() = %v; want %v", observed.name, observed.deadline, wantDeadline)
		}
	}

	cancelChild()
	cancelParent()

	if got := parent.Err(); got != parentErr {
		t.Errorf("parent Err() after cleanup = %v; want captured reason %v", got, parentErr)
	}
	if got := child.Err(); got != childErr {
		t.Errorf("child Err() after cleanup = %v; want captured reason %v", got, childErr)
	}
}
