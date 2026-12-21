package service

import (
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/armanlife/arman-vpn-client/core/internal/proxy"
)

func TestCheckPublishesBeforeDetailsAndSharesProbe(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		engine := &proxyEngine{controller: &proxy.Controller{}}
		d := &Daemon{engine: engine}
		var probes, lookups atomic.Int32
		probe := func() proxy.ConnectionTestResult {
			probes.Add(1)
			time.Sleep(30 * time.Millisecond)
			return proxy.ConnectionTestResult{At: time.Now(), OK: true, HTTPStatus: 204}
		}
		details := func(r proxy.ConnectionTestResult, _ time.Duration) proxy.ConnectionTestResult {
			lookups.Add(1)
			time.Sleep(40 * time.Second)
			r.ExitIPv4 = "192.0.2.1"
			return r
		}
		start := time.Now()
		returned := make(chan proxy.ConnectionTestResult, 2)
		for _, reason := range []string{"proxy connected", "requested"} {
			go func() { returned <- d.checkConnection(engine, engine.controller, reason, probe, details) }()
		}
		first, second := <-returned, <-returned
		synctest.Wait()
		if !first.OK || first != second || time.Since(start) != 30*time.Millisecond || probes.Load() != 1 || lookups.Load() != 1 {
			t.Fatalf("first=%+v second=%+v elapsed=%s probes=%d lookups=%d", first, second, time.Since(start), probes.Load(), lookups.Load())
		}
		snapshot := d.lastTest
		if snapshot == nil || !snapshot.OK || d.exit != nil {
			t.Fatalf("premature metadata or missing result: %+v", snapshot)
		}
		time.Sleep(40 * time.Second)
		synctest.Wait()
		if d.exit == nil || d.exit.IPv4 != "192.0.2.1" || d.lastTest.ExitIPv4 != "192.0.2.1" || snapshot.ExitIPv4 != "" || engine.idle.inUse != 0 {
			t.Fatalf("latest=%+v, original=%+v, exit=%+v inUse=%d", d.lastTest, snapshot, d.exit, engine.idle.inUse)
		}
	})
}

func TestCheckRejectsLateDetails(t *testing.T) {
	for _, action := range []string{"network", "controller", "engine", "off"} {
		t.Run(action, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				e := &proxyEngine{controller: &proxy.Controller{}}
				d := &Daemon{engine: e}
				res := d.checkConnection(e, e.controller, "requested", func() proxy.ConnectionTestResult {
					return proxy.ConnectionTestResult{At: time.Now(), OK: true}
				}, func(r proxy.ConnectionTestResult, _ time.Duration) proxy.ConnectionTestResult {
					time.Sleep(3 * time.Second)
					r.ExitCountry, r.ExitIPv4 = "GB", "192.0.2.4"
					return r
				})
				synctest.Wait()
				if !res.OK || d.details == nil {
					t.Fatal("probe or background lookup missing")
				}
				switch action {
				case "network":
					d.networkChanges.Add(1)
				case "controller":
					e.controller = &proxy.Controller{}
				case "engine":
					d.engine = &proxyEngine{}
				case "off":
					d.off = true
				}
				time.Sleep(4 * time.Second)
				synctest.Wait()
				if d.details != nil || d.exit != nil || d.lastTest.ExitIPv4 != "" || e.idle.inUse != 0 {
					t.Fatal("stale details published or controller leaked")
				}
			})
		})
	}
}

func TestCheckRejectsStalePassAndSkipsFailedMetadata(t *testing.T) {
	c := &proxy.Controller{}
	e := &proxyEngine{controller: c}
	d := &Daemon{engine: e}
	var calls atomic.Int32
	details := func(r proxy.ConnectionTestResult, _ time.Duration) proxy.ConnectionTestResult { calls.Add(1); return r }
	stale := d.checkConnection(e, c, "requested", func() proxy.ConnectionTestResult {
		d.networkChanges.Add(1)
		return proxy.ConnectionTestResult{At: time.Now(), OK: true}
	}, details)
	if stale.OK || d.lastTest != nil || d.check != nil {
		t.Fatal("published old path")
	}
	failed := d.checkConnection(e, c, "requested", func() proxy.ConnectionTestResult {
		return proxy.ConnectionTestResult{At: time.Now(), Error: "site unavailable"}
	}, details)
	if failed.OK || d.lastTest == nil || d.lastTest.OK || d.details != nil || calls.Load() != 0 {
		t.Fatal("failed path looked successful or fetched metadata")
	}
}
