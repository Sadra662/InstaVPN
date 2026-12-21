package service

import (
	"context"
	"os"
	"sync/atomic"
	"testing"
	"time"

	"github.com/armanlife/arman-vpn-client/core/internal/netstate"
	"github.com/armanlife/arman-vpn-client/core/internal/proxy"
	"github.com/armanlife/arman-vpn-client/core/internal/warp"
)

func TestOperatorAutoConnectDoesNotWaitForSlowLookup(t *testing.T) {
	d := newTestDaemon(t)
	bin, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	// Enable the automatic branch without starting an external engine.
	warp.SetBinary(bin)
	active := warpActive.Swap(false)
	t.Cleanup(func() {
		d.forgetOperator()
		warp.SetBinary("")
		warpActive.Store(active)
	})
	d.cfg.Network.WarpEnabled = true
	release := make(chan struct{})
	var calls atomic.Int32
	d.operatorCache.lookup = func(ctx context.Context) netOperator {
		calls.Add(1)
		select {
		case <-ctx.Done():
			return netOperator{}
		case <-release:
			return netOperator{key: "AS1", country: "IR"}
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	_, err = d.connectWithWarp(ctx, func() (*proxy.Controller, error) {
		return nil, nil
	})
	if err != nil || calls.Load() != 1 {
		t.Fatalf("direct connection: err=%v lookups=%d", err, calls.Load())
	}
	close(release)
	if got := d.operator(ctx); got.key != "AS1" || got.country != "IR" || calls.Load() != 1 {
		t.Fatalf("the lookup should finish and be reused: %+v calls=%d", got, calls.Load())
	}
}

func TestOperatorWaitersShareOneLookup(t *testing.T) {
	d := &Daemon{}
	t.Cleanup(d.forgetOperator)
	var calls atomic.Int32
	release := make(chan struct{})
	d.operatorCache.lookup = func(ctx context.Context) netOperator {
		calls.Add(1)
		select {
		case <-ctx.Done():
			return netOperator{}
		case <-release:
			return netOperator{key: "AS2"}
		}
	}
	const n = 8
	results := make(chan netOperator, n)
	for range n {
		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
			defer cancel()
			results <- d.operator(ctx)
		}()
	}
	for range n {
		if got := <-results; got.key == "AS2" {
			t.Fatal("returned an operator before it was known")
		}
	}
	close(release)
	if got := d.operator(context.Background()); calls.Load() != 1 || got.key != "AS2" {
		t.Fatalf("operator=%+v calls=%d", got, calls.Load())
	}
}

func TestOperatorHandoffIgnoresLateResult(t *testing.T) {
	d := &Daemon{}
	t.Cleanup(d.forgetOperator)
	entered, release := make(chan struct{}), make(chan struct{})
	var calls atomic.Int32
	d.operatorCache.lookup = func(ctx context.Context) netOperator {
		if calls.Add(1) == 1 {
			close(entered)
			// Model an old request that still returns a result after cancel.
			select {
			case <-release:
			case <-time.After(3 * time.Second):
			}
			return netOperator{key: "AS-old"}
		}
		return netOperator{key: "AS-new"}
	}
	first := make(chan struct{})
	go func() {
		defer close(first)
		d.operator(context.Background())
	}()
	select {
	case <-entered:
	case <-time.After(2 * time.Second):
		t.Fatal("operator lookup did not start")
	}
	// Android may report the same route identity for both networks.
	d.forgetOperator()
	got := d.operator(context.Background())
	close(release)
	<-first
	if got.key != "AS-new" || d.currentOperator().key != "AS-new" || netstate.Label() != "AS-new" {
		t.Fatalf("handoff: result=%+v cache=%+v label=%q", got, d.currentOperator(), netstate.Label())
	}
}

func TestOperatorMissDoesNotRepeatUntilRetry(t *testing.T) {
	d := &Daemon{}
	t.Cleanup(d.forgetOperator)
	var calls atomic.Int32
	d.operatorCache.lookup = func(context.Context) netOperator {
		calls.Add(1)
		return netOperator{}
	}
	for range 3 {
		d.operator(context.Background())
	}
	if calls.Load() != 1 {
		t.Fatalf("repeated a failed lookup %d times", calls.Load())
	}
	d.operatorCache.mu.Lock()
	d.operatorCache.retryAt = time.Now().Add(-time.Second)
	d.operatorCache.mu.Unlock()
	d.operator(context.Background())
	if calls.Load() != 2 {
		t.Fatal("failed lookup never retried")
	}
}
