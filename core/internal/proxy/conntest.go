package proxy

import (
	"context"
	"crypto/tls"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptrace"
	"sync"
	"time"
)

const (
	// ConnectionTestURL answers 204 with no body; requesting it through the
	// tunnel measures the full data path without downloading anything.
	ConnectionTestURL     = "https://www.google.com/generate_204"
	ConnectionTestTimeout = 15 * time.Second

	// A response this quick is the way to Mozilla and nothing else, so it
	// is taken as it is. A slower one may be the moment rather than the
	// path: when the VPN comes on, every program's waiting connections go
	// through the new tunnel at once and a measurement taken among them
	// says more about that rush than about the path.
	settledResponseMS = 170
	// How many further measurements such a figure is given. Each is one
	// small request; the lowest of them is the one shown, so a number that
	// was only a moment's queue does not stand as the connection's delay.
	settledResponseTries = 2
	// Each of those waits less than the first request, which has already
	// proved the path works.
	settledResponseTimeout = 4 * time.Second
)

// ConnectionTestResult is the outcome of a test request sent through the
// tunnel. ICMP ping cannot cross the CONNECT proxy, so the test measures
// the stages of an HTTPS request instead.
type ConnectionTestResult struct {
	At    time.Time `json:"at"`
	OK    bool      `json:"ok"`
	Error string    `json:"error,omitempty"`
	// ErrorCode is the Failure code of Error.
	ErrorCode  string `json:"error_code,omitempty"`
	Target     string `json:"target"`
	HTTPStatus int    `json:"http_status,omitempty"`
	// The stages follow each other: opening the tunnel, the TLS handshake,
	// then waiting for the response (ResponseMS). FirstByteMS counts from
	// the start, so it includes the stages before it.
	TunnelMS    int64  `json:"tunnel_ms"`
	TLSMS       int64  `json:"tls_ms"`
	ResponseMS  int64  `json:"response_ms"`
	FirstByteMS int64  `json:"first_byte_ms"`
	TotalMS     int64  `json:"total_ms"`
	ExitIPv4    string `json:"exit_ipv4,omitempty"`
	ExitIPv6    string `json:"exit_ipv6,omitempty"`
	ExitCountry string `json:"exit_country,omitempty"`
	ExitCity    string `json:"exit_city,omitempty"`
	ExitNetwork string `json:"exit_network,omitempty"`
	ExitError   string `json:"exit_error,omitempty"`
}

// Exit returns the public IP part of the result.
func (r ConnectionTestResult) Exit() ExitProbeResult {
	return ExitProbeResult{IPv4: r.ExitIPv4, IPv6: r.ExitIPv6, CountryCode: r.ExitCountry, City: r.ExitCity, Network: r.ExitNetwork}
}

// RunConnectionTest requests ConnectionTestURL through opener and then
// finds the public IP and its place, waiting exitTimeout for each service
// (0 skips that check).
func RunConnectionTest(opener tunnelOpener, target string, exitTimeout, timeout time.Duration) ConnectionTestResult {
	result, attempted := probeConnection(opener, target, timeout)
	if !attempted {
		return result
	}
	return EnrichConnectionTest(opener, result, exitTimeout)
}

// RunBasicConnectionTest tests the data path once. The result can be
// published immediately, before any latency retries or exit lookups.
func RunBasicConnectionTest(opener tunnelOpener, target string, timeout time.Duration) ConnectionTestResult {
	result, _ := probeConnection(opener, target, timeout)
	return result
}

// probeConnection also reports whether the request could be constructed.
// As before, an invalid target must not cause any exit lookups.
func probeConnection(opener tunnelOpener, target string, timeout time.Duration) (ConnectionTestResult, bool) {
	result := ConnectionTestResult{At: time.Now(), Target: target}
	// Dial and trace callbacks can still be running when Do times out.
	// Snapshot their times together with the tunnel's status.
	var mu sync.Mutex
	var tunnelOpened, tlsStart, tlsDone, firstByte time.Time
	tunnelUp := false
	stamp := func(at *time.Time) {
		mu.Lock()
		*at = time.Now()
		mu.Unlock()
	}

	transport := &http.Transport{
		Proxy:               nil,
		DisableKeepAlives:   true,
		TLSHandshakeTimeout: timeout,
		TLSClientConfig:     &tls.Config{MinVersion: tls.VersionTLS12},
		DialContext: func(ctx context.Context, _, authority string) (net.Conn, error) {
			conn, err := openTunnelContext(ctx, opener, authority)
			mu.Lock()
			tunnelOpened = time.Now()
			if err == nil {
				tunnelUp = true
			}
			mu.Unlock()
			return conn, err
		},
	}
	defer transport.CloseIdleConnections()
	client := &http.Client{Transport: transport, Timeout: timeout}

	trace := &httptrace.ClientTrace{
		TLSHandshakeStart:    func() { stamp(&tlsStart) },
		TLSHandshakeDone:     func(tls.ConnectionState, error) { stamp(&tlsDone) },
		GotFirstResponseByte: func() { stamp(&firstByte) },
	}
	ctx := httptrace.WithClientTrace(context.Background(), trace)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		result.Error, result.ErrorCode = err.Error(), FailureOther
		return result, false
	}
	req.Header.Set("User-Agent", "arman-vpn-connection-test/1")

	started := time.Now()
	resp, err := client.Do(req)
	if err == nil {
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 64*1024))
		_ = resp.Body.Close()
		result.HTTPStatus = resp.StatusCode
	}
	result.TotalMS = time.Since(started).Milliseconds()
	mu.Lock()
	result.TunnelMS = elapsedMS(started, tunnelOpened)
	result.TLSMS = elapsedMS(tlsStart, tlsDone)
	result.FirstByteMS = elapsedMS(started, firstByte)
	sent := tlsDone
	if sent.IsZero() {
		sent = tunnelOpened
	}
	result.ResponseMS = elapsedMS(sent, firstByte)
	up := tunnelUp
	mu.Unlock()
	switch {
	case err != nil && up:
		// Mozilla connected; the test site, or the way to it from
		// Mozilla's exit, failed.
		result.Error, result.ErrorCode = err.Error(), FailureTestSite
	case err != nil:
		result.Error, result.ErrorCode = err.Error(), FailureCode(err)
	case resp.StatusCode >= 400:
		result.Error = fmt.Sprintf("the test site answered HTTP %d", resp.StatusCode)
		result.ErrorCode = FailureTestSite
	default:
		result.OK = true
	}
	return result, true
}

// EnrichConnectionTest refines the delay and looks up the exit on a copy
// of the basic result. Neither optional step changes the connectivity
// verdict or the time of the original request. A zero exitTimeout skips
// the IP lookup.
func EnrichConnectionTest(opener tunnelOpener, result ConnectionTestResult, exitTimeout time.Duration) ConnectionTestResult {
	if result.OK && result.ResponseMS > settledResponseMS {
		for range settledResponseTries {
			probe := RunBasicConnectionTest(opener, result.Target, settledResponseTimeout)
			if !probe.OK {
				break
			}
			if probe.ResponseMS > 0 && probe.ResponseMS < result.ResponseMS {
				result.ResponseMS = probe.ResponseMS
			}
			if result.ResponseMS <= settledResponseMS {
				break
			}
		}
	}

	if exitTimeout > 0 {
		exit, err := VerifyExit(opener, exitTimeout)
		if err != nil {
			result.ExitError = err.Error()
		} else {
			result.ExitIPv4, result.ExitIPv6 = exit.IPv4, exit.IPv6
			result.ExitCountry, result.ExitCity, result.ExitNetwork = exit.CountryCode, exit.City, exit.Network
		}
	}
	return result
}

// HTTPClient sends the program's own requests, such as list downloads,
// through the proxy's tunnels.
func (c *Controller) HTTPClient(timeout time.Duration) *http.Client {
	transport := &http.Transport{
		Proxy:               nil,
		TLSHandshakeTimeout: timeout,
		TLSClientConfig:     &tls.Config{MinVersion: tls.VersionTLS12},
		DialContext: func(ctx context.Context, _, authority string) (net.Conn, error) {
			return openTunnelContext(ctx, c, authority)
		},
	}
	return &http.Client{Transport: transport, Timeout: timeout}
}

func elapsedMS(from, to time.Time) int64 {
	if from.IsZero() || to.IsZero() || to.Before(from) {
		return 0
	}
	return to.Sub(from).Milliseconds()
}
