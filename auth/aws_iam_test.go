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

package auth

import (
	"context"
	"errors"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/go-sql-driver/mysql"
)

type recordingIAMProvider struct {
	*AWSIAMAuth
	beforeConnect func(context.Context, *mysql.Config) error
}

func (p recordingIAMProvider) Authenticate(ctx context.Context, cfg *mysql.Config) error {
	return p.beforeConnect(ctx, cfg)
}

func TestAWSIAMConnectorAuthenticatesEachConnection(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("AWS_CONFIG_FILE", filepath.Join(dir, "config"))
	t.Setenv("AWS_SHARED_CREDENTIALS_FILE", filepath.Join(dir, "credentials"))
	t.Setenv("AWS_PROFILE", "")
	t.Setenv("AWS_ACCESS_KEY_ID", "test-access-key")
	t.Setenv("AWS_SECRET_ACCESS_KEY", "test-secret-key")
	t.Setenv("AWS_SESSION_TOKEN", "test-session-token")
	t.Setenv("AWS_REGION", "us-east-1")

	const (
		host   = "db.example"
		addr   = host + ":3307"
		user   = "scrape_user"
		region = "eu-north-1"
	)
	iam := NewAWSIAMAuth(region, "")
	stop := errors.New("stop before dialing")
	var connections []*mysql.Config
	provider := recordingIAMProvider{
		AWSIAMAuth: iam,
		beforeConnect: func(ctx context.Context, cfg *mysql.Config) error {
			connections = append(connections, cfg)
			if cfg.Passwd != "" {
				t.Fatal("new connection inherited a previous connection's token")
			}
			if cfg.TLS == nil || cfg.TLS.ServerName != host || cfg.TLS.InsecureSkipVerify || cfg.AllowFallbackToPlaintext || !cfg.AllowCleartextPasswords {
				t.Fatal("IAM connection must use verified TLS and enable the MySQL cleartext plugin")
			}
			if err := iam.Authenticate(ctx, cfg); err != nil {
				t.Fatal(err)
			}
			token, err := url.Parse("https://" + cfg.Passwd)
			if err != nil {
				t.Fatal("authentication password is not a parseable token")
			}
			q := token.Query()
			if token.Host != addr || q.Get("Action") != "connect" || q.Get("DBUser") != user ||
				!strings.Contains(q.Get("X-Amz-Credential"), "/"+region+"/rds-db/") ||
				q.Get("X-Amz-Security-Token") != "test-session-token" || q.Get("X-Amz-Signature") == "" {
				t.Fatal("token does not use the connection endpoint, user, region, and credentials")
			}
			return stop
		},
	}
	connector, err := OpenConnector(user+"@tcp("+addr+")/", provider)
	if err != nil {
		t.Fatal(err)
	}
	if len(connections) != 0 {
		t.Fatal("connector creation attempted to authenticate")
	}
	for range 2 {
		if _, err := connector.Connect(t.Context()); !errors.Is(err, stop) {
			t.Fatalf("Connect() error = %v, want authentication hook error", err)
		}
	}
	if len(connections) != 2 || connections[0] == connections[1] {
		t.Fatal("each connection must authenticate with its own configuration")
	}
}

func TestAWSIAMConnectorReturnsTokenError(t *testing.T) {
	const marker = "test-aws-config-value"
	dir := t.TempDir()
	filename := filepath.Join(dir, "config")
	if err := os.WriteFile(filename, []byte("["+marker+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("AWS_CONFIG_FILE", filename)
	t.Setenv("AWS_SHARED_CREDENTIALS_FILE", filepath.Join(dir, "credentials"))
	t.Setenv("AWS_EC2_METADATA_DISABLED", "true")

	connector, err := OpenConnector("exporter@tcp(127.0.0.1:1)/", NewAWSIAMAuth("eu-north-1", ""))
	if err != nil {
		t.Fatal(err)
	}
	_, err = connector.Connect(t.Context())
	if err == nil || !strings.Contains(err.Error(), marker) {
		t.Fatal("connector must return the token source error")
	}
}
