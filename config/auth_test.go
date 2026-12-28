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

package config

import (
	"crypto/tls"
	"os"
	"path/filepath"
	"testing"

	"github.com/go-sql-driver/mysql"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/common/promslog"
)

func TestReloadAWSIAMAuthentication(t *testing.T) {
	const native = "[client]\nuser=native_exporter\n"
	const iam = "[client.iam]\nuser=iam_exporter\nauth=aws-iam\n"
	t.Setenv("MYSQLD_EXPORTER_PASSWORD", "test-password")
	filename := filepath.Join(t.TempDir(), "auth.cnf")
	handler, err := NewAuthConfigHandler(prometheus.NewRegistry())
	if err != nil {
		t.Fatal(err)
	}
	reload := func(contents string) error {
		t.Helper()
		if err := os.WriteFile(filename, []byte(contents), 0o600); err != nil {
			t.Fatal(err)
		}
		return handler.ReloadConfig(filename, "localhost:3306", "", false, promslog.NewNopLogger())
	}

	for _, tt := range []struct {
		name string
		ini  string
	}{
		{name: "inherited password", ini: iam},
		{name: "TLS disabled", ini: iam + "password=\ntls=false\n"},
		{name: "plaintext fallback with custom TLS", ini: iam + "password=\ntls=preferred\ntls-min-version=TLSv1.2\n"},
		{name: "Unix socket", ini: iam + "password=\nsocket=/tmp/mysql.sock\n"},
		{name: "unknown auth", ini: "[client.iam]\nuser=iam_exporter\nauth=unknown\n"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if err := reload(native + tt.ini); err != nil {
				t.Fatalf("reload with a valid native section failed: %v", err)
			}
			if _, ok := handler.GetConfig().Sections["client.iam"]; ok {
				t.Fatal("reload retained an invalid authentication section")
			}
		})
	}

	if err := reload(native + iam + "password=\naws-iam-region=eu-north-1\n"); err != nil {
		t.Fatal(err)
	}
	working := handler.GetConfig()
	if _, ok := working.Sections["client.iam"]; !ok {
		t.Fatal("reload did not retain the valid IAM section")
	}
	if err := reload("[client]\nuser=iam_exporter\nauth=aws-iam\n"); err == nil {
		t.Fatal("reload accepted a configuration with no valid authentication sections")
	}
	if handler.GetConfig() != working {
		t.Fatal("failed reload replaced the working configuration")
	}
}

func TestInvalidAWSIAMReloadPreservesRegisteredTLS(t *testing.T) {
	const section = "iam_tls_reload"
	if err := mysql.RegisterTLSConfig(section, &tls.Config{ServerName: "original.example"}); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { mysql.DeregisterTLSConfig(section) })

	filename := filepath.Join(t.TempDir(), "auth.cnf")
	contents := "[" + section + "]\nuser=exporter\nauth=aws-iam\npassword=invalid-password\ntls-server-name=replacement.example\n"
	if err := os.WriteFile(filename, []byte(contents), 0o600); err != nil {
		t.Fatal(err)
	}
	handler, err := NewAuthConfigHandler(prometheus.NewRegistry())
	if err != nil {
		t.Fatal(err)
	}
	if err := handler.ReloadConfig(filename, "localhost:3306", "", false, promslog.NewNopLogger()); err == nil {
		t.Fatal("reload accepted a configuration with no valid authentication sections")
	}

	cfg, err := mysql.ParseDSN("exporter@tcp(db.example:3306)/?tls=" + section)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.TLS.ServerName != "original.example" {
		t.Fatal("failed reload replaced the TLS settings used by in-flight scrapes")
	}
}
