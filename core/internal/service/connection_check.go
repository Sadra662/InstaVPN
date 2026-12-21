package service

import (
	"strings"
	"time"

	"github.com/armanlife/arman-vpn-client/core/internal/logx"
	"github.com/armanlife/arman-vpn-client/core/internal/proxy"
)

type connectionCheck struct {
	engine     *proxyEngine
	controller *proxy.Controller
	network    uint64
	session    uint64
	done       chan struct{}
	result     proxy.ConnectionTestResult // immutable once done is closed
}

func (c *connectionCheck) matches(e *proxyEngine, controller *proxy.Controller, network uint64) bool {
	return c != nil && c.engine == e && c.controller == controller && c.network == network &&
		c.session == controller.SessionGeneration()
}

// current is called under d.mu. A late reply must not confirm a new path.
func (c *connectionCheck) current(d *Daemon) bool {
	return !d.off && d.engine == c.engine && d.networkChanges.Load() == c.network &&
		c.engine.currentController() == c.controller && c.session == c.controller.SessionGeneration()
}

type enrichTest func(proxy.ConnectionTestResult, time.Duration) proxy.ConnectionTestResult

func (d *Daemon) checkConnection(engine *proxyEngine, controller *proxy.Controller, why string,
	probe func() proxy.ConnectionTestResult, enrich enrichTest) proxy.ConnectionTestResult {
	started := time.Now()
	d.mu.Lock()
	network := d.networkChanges.Load()
	if pending := d.check; pending.matches(engine, controller, network) {
		d.mu.Unlock()
		<-pending.done
		return pending.result
	}
	c := &connectionCheck{engine: engine, controller: controller, network: network, session: controller.SessionGeneration(), done: make(chan struct{})}
	if !c.current(d) {
		d.mu.Unlock()
		return staleCheck(started)
	}
	d.check = c
	d.mu.Unlock()

	result := probe()
	d.mu.Lock()
	if d.check != c || !c.current(d) {
		if d.check == c {
			d.check = nil
		}
		c.result = staleCheck(started)
		close(c.done)
		d.mu.Unlock()
		return c.result
	}
	if passStands(d.lastTest, d.lastPassAt, result) && !d.lastTest.At.Before(d.networkChangedAt) {
		result = *d.lastTest
	}
	c.result = result
	d.lastTest = &c.result
	d.check = nil
	if result.OK {
		d.lastPassAt = time.Now()
	}
	// One metadata lookup per live path. A replacement session may have a
	// different exit even if its controller and network haven't changed.
	lookup := result.OK && !d.details.matches(engine, controller, network)
	if lookup {
		d.details = c
	}
	close(c.done)
	d.mu.Unlock()

	if !result.OK {
		logx.Warn("connection test failed reason=%s err=%s", why, result.Error)
		return result
	}
	if !warpActive.Load() {
		go d.provisionWarp()
	}
	logPass := logx.Info
	if d.testPassRepeats(controller.Transport(), time.Now()) {
		logPass = logx.Debug
	}
	logPass("connection test passed reason=%s total_ms=%d tunnel_ms=%d", why, result.TotalMS, result.TunnelMS)
	if lookup {
		go d.completeCheck(c, enrich, exitCheckTimeout)
	}
	return result
}

func staleCheck(started time.Time) proxy.ConnectionTestResult {
	return proxy.ConnectionTestResult{At: started, Error: "connection changed during the test", ErrorCode: proxy.FailureOther}
}

// completeCheck holds a separate reservation while the UI and auto-connect
// can already use the result. Never modify a value handed to a status reader.
func (d *Daemon) completeCheck(c *connectionCheck, enrich enrichTest, timeout time.Duration) {
	active := c.engine.reserve()
	if active != nil {
		defer c.engine.releaseFunc()()
	}
	d.mu.Lock()
	if active != c.controller || d.details != c || !c.current(d) {
		if d.details == c {
			d.details = nil
		}
		d.mu.Unlock()
		return
	}
	d.mu.Unlock()
	full := enrich(c.result, timeout)
	exit := full.Exit()
	d.mu.Lock()
	if d.details != c {
		d.mu.Unlock()
		return
	}
	d.details = nil
	if !c.current(d) || d.lastTest == nil || !d.lastTest.OK {
		d.mu.Unlock()
		return
	}
	if d.lastTest == &c.result {
		d.lastTest = &full
	}
	if exit.IP() != "" {
		d.exit = &exit
	}
	d.mu.Unlock()
	logx.Debug("connection details ready took=%s place=%q", time.Since(full.At).Round(time.Millisecond), exit.Place())
	if selected, _ := c.engine.selection(); selected.CountryCode != "" && exit.CountryCode != "" &&
		!strings.EqualFold(selected.CountryCode, exit.CountryCode) && !selected.IsRecommended() {
		logx.Warn("public IP country differs from the selected location configured_country_code=%s public_ip_country_code=%s", selected.CountryCode, exit.CountryCode)
	}
}
