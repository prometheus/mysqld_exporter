// Copyright The Prometheus Authors
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
// http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package main

import (
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/prometheus/mysqld_exporter/config"
)

func testLogger() *slog.Logger {
	return slog.New(slog.DiscardHandler)
}

func targetAddress(target string) (string, error) { return target, nil }

// blockingHandler signals on started when a request enters and holds it until
// release is closed.
func blockingHandler(started chan<- struct{}, release <-chan struct{}) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		started <- struct{}{}
		<-release
		w.WriteHeader(http.StatusOK)
	}
}

func serve(h http.Handler, url string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, url, nil))
	return rec
}

func waitStarted(t *testing.T, started <-chan struct{}) {
	t.Helper()
	select {
	case <-started:
	case <-time.After(5 * time.Second):
		t.Fatal("handler did not start")
	}
}

func TestScrapeGuardRejectsConcurrentSameTarget(t *testing.T) {
	started := make(chan struct{}, 2)
	release := make(chan struct{})
	h := newScrapeGuard(targetAddress).wrap(blockingHandler(started, release), testLogger())

	done := make(chan *httptest.ResponseRecorder, 1)
	go func() { done <- serve(h, "/metrics?target=db1:3306") }()
	waitStarted(t, started)

	rec := serve(h, "/metrics?target=db1:3306")
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("concurrent scrape: got status %d, want %d", rec.Code, http.StatusServiceUnavailable)
	}
	if rec.Header().Get("Retry-After") == "" {
		t.Error("expected a Retry-After header on the rejected scrape")
	}

	close(release)
	if first := <-done; first.Code != http.StatusOK {
		t.Fatalf("first scrape: got status %d, want %d", first.Code, http.StatusOK)
	}
}

func TestScrapeGuardAllowsSequentialScrapes(t *testing.T) {
	h := newScrapeGuard(targetAddress).wrap(func(w http.ResponseWriter, r *http.Request) {}, testLogger())
	for i := range 3 {
		if rec := serve(h, "/metrics?target=db1"); rec.Code != http.StatusOK {
			t.Fatalf("scrape %d: got status %d, want %d", i, rec.Code, http.StatusOK)
		}
	}
}

func TestScrapeGuardDifferentTargetsAreIndependent(t *testing.T) {
	started := make(chan struct{}, 2)
	release := make(chan struct{})
	h := newScrapeGuard(targetAddress).wrap(blockingHandler(started, release), testLogger())

	done := make(chan *httptest.ResponseRecorder, 2)
	go func() { done <- serve(h, "/metrics?target=db1") }()
	waitStarted(t, started)
	go func() { done <- serve(h, "/metrics?target=db2") }()
	waitStarted(t, started)

	close(release)
	for range 2 {
		if rec := <-done; rec.Code != http.StatusOK {
			t.Fatalf("got status %d, want %d", rec.Code, http.StatusOK)
		}
	}
}

func TestScrapeGuardSharedBetweenMetricsAndProbe(t *testing.T) {
	started := make(chan struct{}, 2)
	release := make(chan struct{})
	g := newScrapeGuard(targetAddress)
	metrics := g.wrap(blockingHandler(started, release), testLogger())
	probe := g.wrap(blockingHandler(started, release), testLogger())

	done := make(chan *httptest.ResponseRecorder, 1)
	go func() { done <- serve(metrics, "/metrics?target=db1") }()
	waitStarted(t, started)

	if rec := serve(probe, "/probe?target=db1"); rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("probe during metrics scrape: got status %d, want %d", rec.Code, http.StatusServiceUnavailable)
	}

	close(release)
	<-done
}

func TestScrapeGuardComparesResolvedAddresses(t *testing.T) {
	oldHandler := c
	t.Cleanup(func() { c = oldHandler })

	hostConfig := config.MySqlConfig{Host: "db.example"}
	socketConfig := config.MySqlConfig{Socket: "/run/mysqld.sock"}
	for _, tc := range []struct {
		name     string
		client   config.MySqlConfig
		probe    string
		wantCode int
	}{
		{"same host and port", hostConfig, "db.example:3306", http.StatusServiceUnavailable},
		{"other port", hostConfig, "db.example:3307", http.StatusOK},
		{"same socket", socketConfig, "unix:///run/mysqld.sock", http.StatusServiceUnavailable},
		{"target without a port", hostConfig, "db.example", http.StatusOK},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c = &config.AuthConfigHandler{Config: &config.AuthConfig{
				Sections: map[string]config.MySqlConfig{"client": tc.client},
			}}
			started := make(chan struct{}, 1)
			release := make(chan struct{})
			g := newScrapeGuard(clientAddress)
			metrics := g.wrap(blockingHandler(started, release), testLogger())
			probe := g.wrap(func(w http.ResponseWriter, r *http.Request) {}, testLogger())

			done := make(chan *httptest.ResponseRecorder, 1)
			go func() { done <- serve(metrics, "/metrics") }()
			waitStarted(t, started)

			if rec := serve(probe, "/probe?target="+tc.probe); rec.Code != tc.wantCode {
				t.Errorf("probe during metrics scrape: got status %d, want %d", rec.Code, tc.wantCode)
			}

			close(release)
			<-done
		})
	}
}

func TestScrapeGuardReleasesAfterPanic(t *testing.T) {
	g := newScrapeGuard(targetAddress)
	h := g.wrap(func(w http.ResponseWriter, r *http.Request) { panic(http.ErrAbortHandler) }, testLogger())
	func() {
		defer func() { _ = recover() }()
		serve(h, "/metrics?target=db1")
	}()
	if !g.acquire("db1") {
		t.Fatal("target still marked in flight after the handler panicked")
	}
}

func TestScrapeGuardDisabledWhenNil(t *testing.T) {
	var g *scrapeGuard
	started := make(chan struct{}, 2)
	release := make(chan struct{})
	h := g.wrap(blockingHandler(started, release), testLogger())

	done := make(chan *httptest.ResponseRecorder, 2)
	go func() { done <- serve(h, "/metrics?target=db1") }()
	waitStarted(t, started)
	go func() { done <- serve(h, "/metrics?target=db1") }()
	waitStarted(t, started)

	close(release)
	for range 2 {
		if rec := <-done; rec.Code != http.StatusOK {
			t.Fatalf("got status %d, want %d", rec.Code, http.StatusOK)
		}
	}
}
