package proxy

import (
	"crypto/x509"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

// A slow success should be usable even if every later probe fails.
func TestBasicConnectionTestDefersRetries(t *testing.T) {
	t.Parallel()
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		if requests.Add(1) == 1 {
			time.Sleep((settledResponseMS + 30) * time.Millisecond)
			w.WriteHeader(http.StatusNoContent)
			return
		}
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer server.Close()
	opener := tunnelToAddr(server.Listener.Addr().String())
	basic := RunBasicConnectionTest(opener, "http://test.invalid/generate_204", 5*time.Second)
	if !basic.OK || basic.ResponseMS <= settledResponseMS || requests.Load() != 1 {
		t.Fatalf("expected one slow success, got %+v after %d requests", basic, requests.Load())
	}
	full := EnrichConnectionTest(opener, basic, 0)
	if full != basic || requests.Load() != 2 {
		t.Fatalf("failed retry changed the verdict or ran again: %+v after %d requests", full, requests.Load())
	}
}

func TestConnectionTestEnrichmentKeepsOriginalMeasurement(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprint(w, "ip=203.0.113.8\nloc=BE\n")
	}))
	defer server.Close()
	oldRoots, oldV4, oldV6, oldDetails := exitProbeRoots, exitCheckIPv4URLs, exitCheckIPv6URLs, exitDetailsURLs
	t.Cleanup(func() {
		exitProbeRoots, exitCheckIPv4URLs, exitCheckIPv6URLs, exitDetailsURLs = oldRoots, oldV4, oldV6, oldDetails
	})
	exitProbeRoots = x509.NewCertPool()
	exitProbeRoots.AddCert(server.Certificate())
	exitCheckIPv4URLs, exitCheckIPv6URLs, exitDetailsURLs = []string{server.URL}, nil, nil
	basic := ConnectionTestResult{At: time.Now(), OK: true, ResponseMS: 30, TotalMS: 91, HTTPStatus: 204}
	full := EnrichConnectionTest(tunnelToAddr(server.Listener.Addr().String()), basic, 5*time.Second)
	want := basic
	want.ExitIPv4, want.ExitCountry = "203.0.113.8", "BE"
	if full != want {
		t.Fatalf("unexpected enriched result: %+v", full)
	}
	failed := EnrichConnectionTest(&countingOpener{}, basic, time.Second)
	if failed.ExitError == "" {
		t.Fatal("expected an exit error")
	}
	failed.ExitError = ""
	if failed != basic {
		t.Fatalf("exit failure changed the initial test: %+v", failed)
	}
}

func TestConnectionTestInvalidTargetMakesNoRequests(t *testing.T) {
	t.Parallel()
	opener := &countingOpener{}
	got := RunConnectionTest(opener, "https://[", time.Second, time.Second)
	if got.OK || got.ErrorCode != FailureOther || opener.opened.Load() != 0 {
		t.Fatalf("invalid target: %+v after %d requests", got, opener.opened.Load())
	}
}
