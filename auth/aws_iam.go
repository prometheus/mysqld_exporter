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
	"crypto/tls"
	"errors"

	"github.com/go-sql-driver/mysql"
	"github.com/sysadmind/awsauth"
)

// AWSIAMAuth generates RDS IAM tokens for the effective endpoint and user.
type AWSIAMAuth struct {
	tokens *awsauth.TokenSource
}

var _ Provider = (*AWSIAMAuth)(nil)

// NewAWSIAMAuth uses awsauth's credential chain, with optional region and role overrides.
func NewAWSIAMAuth(region, roleARN string) *AWSIAMAuth {
	return &AWSIAMAuth{tokens: awsauth.NewTokenSource(awsauth.Options{
		Region:     region,
		RoleARN:    roleARN,
		IMDSRegion: true,
	})}
}

func (*AWSIAMAuth) Name() ProviderType {
	return AWSIAM
}

func (*AWSIAMAuth) Configure(cfg *mysql.Config) error {
	if cfg.User == "" {
		return errors.New("a database user is required")
	}
	if cfg.Passwd != "" {
		return errors.New("a password must not be set")
	}
	if cfg.Net != "tcp" {
		return errors.New("a TCP endpoint is required")
	}
	if cfg.TLS == nil && cfg.TLSConfig == "" {
		cfg.TLS = &tls.Config{}
	}
	if cfg.TLS == nil || cfg.AllowFallbackToPlaintext {
		return errors.New("TLS is required and plaintext fallback is not allowed")
	}
	cfg.AllowCleartextPasswords = true
	return nil
}

func (a *AWSIAMAuth) Authenticate(ctx context.Context, cfg *mysql.Config) error {
	token, err := a.tokens.Token(ctx, cfg.Addr, cfg.User)
	if err != nil {
		return err
	}
	cfg.Passwd = token
	return nil
}
