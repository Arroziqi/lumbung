package events

import (
	"context"
	"errors"
	"testing"
)

type pinged struct{}

func (pinged) EventName() string { return "test.Pinged" }

func TestPublishOutsideTxRunsBothModes(t *testing.T) {
	t.Parallel()
	b := NewBus()
	var calls []string
	b.Subscribe("test.Pinged", "sync", SyncInTx, func(context.Context, Event) error { calls = append(calls, "sync"); return nil })
	b.Subscribe("test.Pinged", "async", AfterCommit, func(context.Context, Event) error { calls = append(calls, "async"); return nil })
	if err := b.Publish(context.Background(), pinged{}); err != nil {
		t.Fatal(err)
	}
	if len(calls) != 2 || calls[0] != "sync" || calls[1] != "async" {
		t.Fatalf("calls = %v", calls)
	}
}

func TestSyncErrorAborts(t *testing.T) {
	t.Parallel()
	b := NewBus()
	b.Subscribe("test.Pinged", "boom", SyncInTx, func(context.Context, Event) error { return errors.New("boom") })
	if err := b.Publish(context.Background(), pinged{}); err == nil {
		t.Fatal("expected sync handler error")
	}
}

func TestAfterCommitRetries(t *testing.T) {
	t.Parallel()
	b := NewBus()
	n := 0
	b.Subscribe("test.Pinged", "flaky", AfterCommit, func(context.Context, Event) error {
		n++
		if n < 3 {
			return errors.New("transient")
		}
		return nil
	})
	_ = b.Publish(context.Background(), pinged{})
	if n != 3 {
		t.Fatalf("attempts = %d; want 3", n)
	}
}
