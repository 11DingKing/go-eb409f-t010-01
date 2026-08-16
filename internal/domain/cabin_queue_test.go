package domain

import (
	"context"
	"errors"
	"testing"
	"time"
)

// waitForQueueLen blocks until the cabin's wait queue holds exactly n operators.
func waitForQueueLen(t *testing.T, c *Cabin, n int) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for c.QueueLen() != n {
		if time.Now().After(deadline) {
			t.Fatalf("queue length = %d, want %d", c.QueueLen(), n)
		}
		time.Sleep(2 * time.Millisecond)
	}
}

// TestCancelledWaiterKeepsEarlierWaitersQueued checks what happens to a queue of
// operators when one of them gives up: the operators that queued before it must
// keep their place and must still be promoted once the permission is released.
func TestCancelledWaiterKeepsEarlierWaitersQueued(t *testing.T) {
	c := NewCabin("cabin-queue", "zone-Q")

	if err := c.AcquirePermission(context.Background(), "op-holder"); err != nil {
		t.Fatalf("holder acquire: %v", err)
	}

	firstErr := make(chan error, 1)
	go func() { firstErr <- c.AcquirePermission(context.Background(), "op-first") }()
	waitForQueueLen(t, c, 1)

	secondCtx, cancelSecond := context.WithCancel(context.Background())
	secondErr := make(chan error, 1)
	go func() { secondErr <- c.AcquirePermission(secondCtx, "op-second") }()
	waitForQueueLen(t, c, 2)

	// The second operator in line gives up.
	cancelSecond()
	select {
	case err := <-secondErr:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("giving-up waiter err = %v, want context.Canceled", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("giving-up waiter never returned")
	}

	if got := c.QueueLen(); got != 1 {
		t.Fatalf("queue length after one waiter gave up = %d, want 1 (op-first must stay queued)", got)
	}

	if err := c.ReleasePermission("op-holder"); err != nil {
		t.Fatalf("release: %v", err)
	}
	select {
	case err := <-firstErr:
		if err != nil {
			t.Fatalf("op-first acquire: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("op-first was never promoted after the permission was released")
	}
	if got := c.Holder(); got != "op-first" {
		t.Fatalf("holder = %q, want op-first", got)
	}
}
