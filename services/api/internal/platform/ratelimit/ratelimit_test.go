package ratelimit

import (
	"fmt"
	"testing"
	"time"
)

type clk struct{ t time.Time }

func (c *clk) Now() time.Time { return c.t }

func TestLimiter_FixedWindow(t *testing.T) {
	t.Parallel()
	c := &clk{t: time.Date(2026, 11, 29, 8, 0, 0, 0, time.UTC)}
	l := New(c)
	for i := 1; i <= 3; i++ {
		if ok, _ := l.Allow("k", 3, time.Hour); !ok {
			t.Fatalf("call %d must pass", i)
		}
	}
	c.t = c.t.Add(10 * time.Minute)
	ok, retry := l.Allow("k", 3, time.Hour)
	if ok || retry != 50*time.Minute {
		t.Fatalf("4th call = %v, retry %v; want blocked, 50m", ok, retry)
	}
	if ok, _ := l.Allow("other", 3, time.Hour); !ok {
		t.Fatal("keys are independent")
	}
	c.t = c.t.Add(50 * time.Minute)
	if ok, _ := l.Allow("k", 3, time.Hour); !ok {
		t.Fatal("new window must pass")
	}
}

func TestLimiter_SweepsOldKeys(t *testing.T) {
	t.Parallel()
	c := &clk{t: time.Now()}
	l := New(c)
	l.Allow("old", 1, time.Minute)
	c.t = c.t.Add(25 * time.Hour)
	for i := 0; i < 1024; i++ {
		l.Allow(fmt.Sprint("k", i), 1, time.Minute)
	}
	if _, found := l.m["old"]; found {
		t.Fatal("old window must be swept")
	}
}
