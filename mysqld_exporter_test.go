// Copyright 2018 The Prometheus Authors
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
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/alecthomas/kingpin/v2"
	"github.com/google/go-cmp/cmp"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/common/promslog"
	"github.com/prometheus/mysqld_exporter/collector"
	"github.com/prometheus/mysqld_exporter/config"
)

// bin stores information about path of executable and attached port
type bin struct {
	path string
	port int
}

// TestBin builds, runs and tests binary.
func TestBin(t *testing.T) {
	var err error
	binName := "mysqld_exporter"

	binDir, err := os.MkdirTemp("/tmp", binName+"-test-bindir-")
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		err := os.RemoveAll(binDir)
		if err != nil {
			t.Fatal(err)
		}
	}()

	importpath := "github.com/prometheus/common"
	path := binDir + "/" + binName
	xVariables := map[string]string{
		importpath + "/version.Version":  "gotest-version",
		importpath + "/version.Branch":   "gotest-branch",
		importpath + "/version.Revision": "gotest-revision",
	}
	var ldflags []string
	for x, value := range xVariables {
		ldflags = append(ldflags, fmt.Sprintf("-X %s=%s", x, value))
	}
	cmd := exec.Command(
		"go",
		"build",
		"-o",
		path,
		"-ldflags",
		strings.Join(ldflags, " "),
	)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	err = cmd.Run()
	if err != nil {
		t.Fatalf("Failed to build: %s", err)
	}

	tests := []func(*testing.T, bin){
		testLanding,
		testProbe,
	}

	portStart := 56000
	t.Run(binName, func(t *testing.T) {
		for _, f := range tests {
			fName := runtime.FuncForPC(reflect.ValueOf(f).Pointer()).Name()
			portStart++
			data := bin{
				path: path,
				port: portStart,
			}
			t.Run(fName, func(t *testing.T) {
				t.Parallel()
				f(t, data)
			})
		}
	})
}

func TestValidateExporterFlags(t *testing.T) {
	tests := []struct {
		name                 string
		maxOpenConns         int
		maxIdleConns         int
		connMaxLifetime      time.Duration
		queryTimeout         int
		timeoutOffsetSeconds float64
		wantErr              bool
	}{
		{name: "defaults", maxOpenConns: 2, timeoutOffsetSeconds: defaultTimeoutOffsetSeconds},
		{name: "disabled query timeout", maxOpenConns: 2, queryTimeout: 0},
		{name: "positive query timeout", maxOpenConns: 2, queryTimeout: 1},
		{name: "zero max open connections", maxOpenConns: 0, wantErr: true},
		{name: "negative max open connections", maxOpenConns: -1, wantErr: true},
		{name: "positive idle limit", maxOpenConns: 2, maxIdleConns: 1},
		{name: "negative idle limit", maxOpenConns: 2, maxIdleConns: -1, wantErr: true},
		{name: "positive connection lifetime", maxOpenConns: 2, connMaxLifetime: time.Minute},
		{name: "negative connection lifetime", maxOpenConns: 2, connMaxLifetime: -time.Second, wantErr: true},
		{name: "negative query timeout", maxOpenConns: 2, queryTimeout: -1, wantErr: true},
		{name: "negative timeout offset", maxOpenConns: 2, timeoutOffsetSeconds: -1, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateExporterFlags(tt.maxOpenConns, tt.maxIdleConns, tt.queryTimeout, tt.connMaxLifetime, tt.timeoutOffsetSeconds)
			if (err != nil) != tt.wantErr {
				t.Fatalf("validateExporterFlags() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestConnectionPoolFlags(t *testing.T) {
	// Parsing again restores all flag defaults for other tests.
	t.Cleanup(func() {
		if _, err := kingpin.CommandLine.Parse(nil); err != nil {
			t.Error(err)
		}
	})
	for _, tt := range []struct {
		name        string
		args        []string
		wantMaxOpen int
		wantMaxIdle int
		wantLife    time.Duration
	}{
		{name: "defaults", wantMaxOpen: 2, wantMaxIdle: 1},
		{name: "overrides", args: []string{"--exporter.max_open_connections=4", "--exporter.max_idle_connections=3", "--exporter.conn_max_lifetime=1m30s"}, wantMaxOpen: 4, wantMaxIdle: 3, wantLife: 90 * time.Second},
		{name: "disabled", args: []string{"--exporter.max_idle_connections=0", "--exporter.conn_max_lifetime=0s"}, wantMaxOpen: 2},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := kingpin.CommandLine.Parse(tt.args); err != nil {
				t.Fatal(err)
			}
			cfg := configFromFlags(nil)
			if cfg.ExporterMaxOpenConns != tt.wantMaxOpen || cfg.ExporterMaxIdleConns != tt.wantMaxIdle || cfg.ExporterConnMaxLifetime != tt.wantLife {
				t.Errorf("pool config: max open=%d, max idle=%d, lifetime=%v; want %d, %d, %v", cfg.ExporterMaxOpenConns, cfg.ExporterMaxIdleConns, cfg.ExporterConnMaxLifetime, tt.wantMaxOpen, tt.wantMaxIdle, tt.wantLife)
			}
		})
	}
}

func testLanding(t *testing.T, data bin) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Run exporter.
	cmd := exec.CommandContext(
		ctx,
		data.path,
		"--web.listen-address", fmt.Sprintf(":%d", data.port),
		"--config.my-cnf=test_exporter.cnf",
	)
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer cmd.Wait()
	defer cmd.Process.Kill()

	// Get the main page.
	urlToGet := fmt.Sprintf("http://127.0.0.1:%d", data.port)
	body, err := waitForBody(urlToGet)
	if err != nil {
		t.Fatal(err)
	}
	got := string(body)

	expected := `<html lang="en">
  <head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>MySQLd Exporter</title>
    <style>body {
  font-family: -apple-system,BlinkMacSystemFont,Segoe UI,Roboto,Helvetica Neue,Arial,Noto Sans,Liberation Sans,sans-serif,Apple Color Emoji,Segoe UI Emoji,Segoe UI Symbol,Noto Color Emoji;
  margin: 0;
}
header {
  background-color: #e6522c;
  color: #fff;
  font-size: 1rem;
  padding: 1rem;
}
main {
  padding: 1rem;
}
label {
  display: inline-block;
  width: 0.5em;
}
#pprof {
  border: black 2px solid;
  padding: 1rem;
  width: fit-content;
}

</style>
  </head>
  <body>
    <header>
      <h1>MySQLd Exporter</h1>
    </header>
    <main>
      <h2>Prometheus Exporter for MySQL servers</h2>
      <div>Version: (version=gotest-version, branch=gotest-branch, revision=gotest-revision)</div>
      <div>
        <ul>
          
          <li><a href="/metrics">Metrics</a></li>
          
        </ul>
      </div>
      
      
      
      <div id="pprof">
      Download a detailed report of resource usage (pprof format, from the Go runtime):
      <ul>
        <li><a href="/debug/pprof/heap">heap usage (memory)</a>
        <li><a href="/debug/pprof/profile?seconds=60">CPU usage (60 second profile)</a>
      </ul>
      To visualize and share profiles you can upload to <a href="https://pprof.me" target="_blank" rel="noopener noreferrer">pprof.me</a>
      </div>
      
    </main>
  </body>
</html>
`
	if diff := cmp.Diff(expected, got); diff != "" {
		t.Fatalf("expected != got \n%v\n", diff)
	}
}

func testProbe(t *testing.T, data bin) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Run exporter.
	cmd := exec.CommandContext(
		ctx,
		data.path,
		"--web.listen-address", fmt.Sprintf(":%d", data.port),
		"--config.my-cnf=test_exporter.cnf",
	)
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer cmd.Wait()
	defer cmd.Process.Kill()

	// Get the main page.
	urlToGet := fmt.Sprintf("http://127.0.0.1:%d/probe", data.port)
	body, err := waitForBody(urlToGet)
	if err != nil {
		t.Fatal(err)
	}
	got := strings.TrimSpace(string(body))

	expected := `target is required`

	if got != expected {
		t.Fatalf("got '%s' but expected '%s'", got, expected)
	}
}

// waitForBody is a helper function which makes http calls until http server is up
// and then returns body of the successful call.
func waitForBody(urlToGet string) (body []byte, err error) {
	tries := 60

	// Get data, but we need to wait a bit for http server.
	for i := 0; i <= tries; i++ {
		// Try to get web page.
		body, err = getBody(urlToGet)
		if err == nil {
			return body, err
		}

		// If there is a syscall.ECONNREFUSED error (web server not available) then retry.
		if urlError, ok := err.(*url.Error); ok {
			if opError, ok := urlError.Err.(*net.OpError); ok {
				if osSyscallError, ok := opError.Err.(*os.SyscallError); ok {
					if osSyscallError.Err == syscall.ECONNREFUSED {
						time.Sleep(1 * time.Second)
						continue
					}
				}
			}
		}

		// There was an error, and it wasn't syscall.ECONNREFUSED.
		return nil, err
	}

	return nil, fmt.Errorf("failed to GET %s after %d tries: %s", urlToGet, tries, err)
}

// getBody is a helper function which retrieves http body from given address.
func getBody(urlToGet string) ([]byte, error) {
	resp, err := http.Get(urlToGet)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	return body, nil
}

func TestInnodbTrxCollectorRegistration(t *testing.T) {
	scraper := collector.ScrapeInnodbTrx{}
	if got := scraper.Name(); got != "info_schema.innodb_trx" {
		t.Fatalf("collector name = %q", got)
	}
	cfg := config.NewConfigWithDefaults()
	if enabled, exists := cfg.Collectors[scraper.Name()]; !exists || enabled {
		t.Fatal("InnoDB transaction collector must be registered and disabled by default")
	}
}

func TestSchemaSizeCollectorRegistration(t *testing.T) {
	scraper := collector.ScrapeSchemaSize{}
	if got := scraper.Name(); got != "info_schema.schema_size" {
		t.Fatalf("collector name = %q", got)
	}
	cfg := config.NewConfigWithDefaults()
	if enabled, exists := cfg.Collectors[scraper.Name()]; !exists || enabled {
		t.Fatal("schema size collector must be registered and disabled by default")
	}
}

func Test_filterScrapers(t *testing.T) {
	type args struct {
		scrapers      []collector.Scraper
		collectParams []string
	}
	tests := []struct {
		name string
		args args
		want []collector.Scraper
	}{
		{
			"args_appears_in_collector",
			args{
				[]collector.Scraper{collector.ScrapeGlobalStatus{}},
				[]string{collector.ScrapeGlobalStatus{}.Name()},
			},
			[]collector.Scraper{
				collector.ScrapeGlobalStatus{},
			},
		},
		{
			"args_absent_in_collector",
			args{
				[]collector.Scraper{collector.ScrapeGlobalStatus{}},
				[]string{collector.ScrapeGlobalVariables{}.Name()},
			},
			[]collector.Scraper{collector.ScrapeGlobalStatus{}},
		},
		{
			"respect_params",
			args{
				[]collector.Scraper{
					collector.ScrapeGlobalStatus{},
					collector.ScrapeGlobalVariables{},
				},
				[]string{collector.ScrapeGlobalStatus{}.Name()},
			},
			[]collector.Scraper{
				collector.ScrapeGlobalStatus{},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := filterScrapers(tt.args.scrapers, tt.args.collectParams); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("filterScrapers() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_getScrapeTimeoutSeconds(t *testing.T) {
	type args struct {
		timeoutHeader        string
		timeoutOffsetSeconds float64
	}
	tests := []struct {
		name        string
		args        args
		wantTimeout float64
		wantErr     bool
	}{
		{
			"no_timeout_header",
			args{},
			0, false,
		},
		{
			"zero_timeout_header",
			args{
				timeoutHeader: "0",
			},
			0, false,
		},
		{
			"negative_timeout_header",
			args{
				timeoutHeader: "-5",
			},
			0, true,
		},
		{
			"offset_greater_than_timeout",
			args{
				timeoutHeader:        "5",
				timeoutOffsetSeconds: 6,
			},
			0, true,
		},
		{
			"offset_equal_timeout",
			args{
				timeoutHeader:        "5",
				timeoutOffsetSeconds: 5,
			},
			0, true,
		},
		{
			"offset_less_than_timeout",
			args{
				timeoutHeader:        "5",
				timeoutOffsetSeconds: 1,
			},
			4, false,
		},
		{
			"no_offset",
			args{
				timeoutHeader: "5",
			},
			5, false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			request, err := http.NewRequest(http.MethodGet, "", nil)
			if err != nil {
				t.Fatalf("unexpected error creating http request: %v", err)
			}
			request.Header.Set("X-Prometheus-Scrape-Timeout-Seconds", tt.args.timeoutHeader)

			timeout, err := getScrapeTimeoutSeconds(request, tt.args.timeoutOffsetSeconds)
			if err != nil && !tt.wantErr {
				t.Fatalf("unexpected error: %v", err)
			}
			if err == nil && tt.wantErr {
				t.Fatal("expecting an error, got nil")
			}
			if timeout != tt.wantTimeout {
				t.Fatalf("unexpected timeout, got '%f' but expected '%f'", timeout, tt.wantTimeout)
			}
		})
	}
}

func TestHandlerMissingClientSection(t *testing.T) {
	// A config with only named client sections (for /probe) has no [client]
	// section. /metrics must keep serving the exporter's own metrics while
	// skipping the database scrape instead of dialling localhost. See #840.
	oldConfig := c
	c = &config.AuthConfigHandler{Config: &config.AuthConfig{
		Sections: map[string]config.MySqlConfig{
			"client.other": {User: "exporter", Host: "127.0.0.1", Port: 1},
		},
	}}
	t.Cleanup(func() { c = oldConfig })

	logger := promslog.NewNopLogger()

	req := httptest.NewRequest(http.MethodGet, "/metrics", nil)
	rec := httptest.NewRecorder()
	newHandler(config.NewConfigWithDefaults(), 0, logger)(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d: %s", http.StatusOK, rec.Code, rec.Body.String())
	}
	body := rec.Body.String()
	if !strings.Contains(body, "mysqld_exporter_build_info") {
		t.Fatalf("expected default registry metrics, got %q", body)
	}
	if strings.Contains(body, "mysql_up") {
		t.Fatalf("database collectors must not run without a [client] section, got %q", body)
	}

	// The named-target probe path must still work with the same config.
	probeReq := httptest.NewRequest(http.MethodGet, "/probe?target=127.0.0.1:1&auth_module=client.other", nil)
	probeRec := httptest.NewRecorder()
	handleProbe(config.NewConfigWithDefaults(), 0, logger)(probeRec, probeReq)
	if probeRec.Code != http.StatusOK {
		t.Fatalf("expected probe status %d, got %d: %s", http.StatusOK, probeRec.Code, probeRec.Body.String())
	}
	if !strings.Contains(probeRec.Body.String(), "mysql_up") {
		t.Fatalf("expected probe to report mysql_up, got %q", probeRec.Body.String())
	}
}

func TestHandlerUnformableClientDSN(t *testing.T) {
	// An existing [client] section that cannot form a DSN (here an unreadable
	// ssl-ca file during certificate rotation) must not look like a healthy
	// target: mysql_up 0 is reported without dialing, so `mysql_up != 1`
	// alerts even though the exporter's own metrics are still served.
	oldConfig := c
	c = &config.AuthConfigHandler{Config: &config.AuthConfig{
		Sections: map[string]config.MySqlConfig{
			"client": {
				User:  "exporter",
				Host:  "127.0.0.1",
				Port:  1,
				SslCa: filepath.Join(t.TempDir(), "missing-ca.pem"),
			},
		},
	}}
	t.Cleanup(func() { c = oldConfig })

	req := httptest.NewRequest(http.MethodGet, "/metrics", nil)
	rec := httptest.NewRecorder()
	newHandler(config.NewConfigWithDefaults(), 0, promslog.NewNopLogger())(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d: %s", http.StatusOK, rec.Code, rec.Body.String())
	}
	body := rec.Body.String()
	if !strings.Contains(body, "mysqld_exporter_build_info") {
		t.Fatalf("expected default registry metrics, got %q", body)
	}
	if !hasMetricLine(body, "mysql_up", "0") {
		t.Fatalf("expected mysql_up 0 for the unformable target, got %q", body)
	}
	if strings.Contains(body, "exporter_collector_success") {
		t.Fatalf("database collectors must not run for an unformable target, got %q", body)
	}
}

func TestHandlerRejectedDefaultClientSection(t *testing.T) {
	// The file defines a [client] section that fails validation (here an
	// unsupported auth type) next to a valid named section. ReloadConfig keeps
	// the named section and succeeds, but the rejected default must still
	// report mysql_up 0 instead of the self-only response reserved for a
	// config that never defines [client].
	path := filepath.Join(t.TempDir(), "my.cnf")
	cnf := "[client]\nuser = exporter\nauth = unsupported\n\n[named]\nuser = exporter\nhost = 127.0.0.1\nport = 3306\n"
	if err := os.WriteFile(path, []byte(cnf), 0o600); err != nil {
		t.Fatal(err)
	}

	handler, err := config.NewAuthConfigHandler(prometheus.NewRegistry())
	if err != nil {
		t.Fatalf("unexpected handler error: %v", err)
	}
	if err := handler.ReloadConfig(path, "127.0.0.1:3306", "", false, promslog.NewNopLogger()); err != nil {
		t.Fatalf("unexpected reload error: %v", err)
	}
	if !handler.GetConfig().DefaultSectionRejected {
		t.Fatal("expected the rejected default [client] section to be recorded")
	}
	if _, ok := handler.GetConfig().Sections["client"]; ok {
		t.Fatal("rejected default [client] section must not be published")
	}

	oldConfig := c
	c = handler
	t.Cleanup(func() { c = oldConfig })

	logger := promslog.NewNopLogger()
	req := httptest.NewRequest(http.MethodGet, "/metrics", nil)
	rec := httptest.NewRecorder()
	newHandler(config.NewConfigWithDefaults(), 0, logger)(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d: %s", http.StatusOK, rec.Code, rec.Body.String())
	}
	body := rec.Body.String()
	if !strings.Contains(body, "mysqld_exporter_build_info") {
		t.Fatalf("expected default registry metrics, got %q", body)
	}
	if !hasMetricLine(body, "mysql_up", "0") {
		t.Fatalf("expected mysql_up 0 for the rejected default target, got %q", body)
	}
	if strings.Contains(body, "exporter_collector_success") {
		t.Fatalf("database collectors must not run for a rejected target, got %q", body)
	}

	// The retained named section must still be usable through /probe.
	probeReq := httptest.NewRequest(http.MethodGet, "/probe?target=127.0.0.1:1&auth_module=named", nil)
	probeRec := httptest.NewRecorder()
	handleProbe(config.NewConfigWithDefaults(), 0, logger)(probeRec, probeReq)
	if probeRec.Code != http.StatusOK {
		t.Fatalf("expected probe status %d, got %d: %s", http.StatusOK, probeRec.Code, probeRec.Body.String())
	}
	if !strings.Contains(probeRec.Body.String(), "mysql_up") {
		t.Fatalf("expected probe to report mysql_up, got %q", probeRec.Body.String())
	}
}

func TestHandlerAbsentClientSectionAfterReload(t *testing.T) {
	// A config file that only defines named sections has no default target on
	// purpose. Reloading it must not record a rejection, so /metrics keeps
	// serving the exporter's own metrics without mysql_up.
	path := filepath.Join(t.TempDir(), "my.cnf")
	cnf := "[named]\nuser = exporter\nhost = 127.0.0.1\nport = 3306\n"
	if err := os.WriteFile(path, []byte(cnf), 0o600); err != nil {
		t.Fatal(err)
	}

	handler, err := config.NewAuthConfigHandler(prometheus.NewRegistry())
	if err != nil {
		t.Fatalf("unexpected handler error: %v", err)
	}
	if err := handler.ReloadConfig(path, "127.0.0.1:3306", "", false, promslog.NewNopLogger()); err != nil {
		t.Fatalf("unexpected reload error: %v", err)
	}
	if handler.GetConfig().DefaultSectionRejected {
		t.Fatal("an absent default [client] section must not be reported as rejected")
	}

	oldConfig := c
	c = handler
	t.Cleanup(func() { c = oldConfig })

	req := httptest.NewRequest(http.MethodGet, "/metrics", nil)
	rec := httptest.NewRecorder()
	newHandler(config.NewConfigWithDefaults(), 0, promslog.NewNopLogger())(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d: %s", http.StatusOK, rec.Code, rec.Body.String())
	}
	body := rec.Body.String()
	if !strings.Contains(body, "mysqld_exporter_build_info") {
		t.Fatalf("expected default registry metrics, got %q", body)
	}
	if strings.Contains(body, "mysql_up") {
		t.Fatalf("database collectors must not run without a [client] section, got %q", body)
	}
}

// hasMetricLine reports whether the text exposition contains name with value.
func hasMetricLine(body, name, value string) bool {
	for _, line := range strings.Split(body, "\n") {
		if line == name+" "+value {
			return true
		}
	}
	return false
}
