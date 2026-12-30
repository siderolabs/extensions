// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at http://mozilla.org/MPL/2.0/.

package main

import (
	"encoding/base64"
	"testing"

	"github.com/siderolabs/kms-client/api/kms"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestParseCmdline(t *testing.T) {
	cmdline := "console=ttyS0 kms_tang.endpoint=http://old kms_tang.endpoint=http://tang/ kms_tang.thumbprint=abc\n"

	cfg, err := parseCmdline(cmdline)
	if err != nil {
		t.Fatal(err)
	}

	want := tangConfig{URL: "http://tang", Thumbprint: "abc"}
	if *cfg != want {
		t.Fatalf("got %+v, want %+v", *cfg, want)
	}
}

func TestParseCmdlineErrors(t *testing.T) {
	tests := map[string]string{
		"empty":              "",
		"missing thumbprint": "kms_tang.endpoint=http://tang",
		"missing endpoint":   "kms_tang.thumbprint=abc",
		"empty endpoint":     "kms_tang.endpoint= kms_tang.thumbprint=abc",
		"quoted endpoint":    `kms_tang.endpoint="http://tang" kms_tang.thumbprint=abc`,
		"https endpoint":     "kms_tang.endpoint=https://tang kms_tang.thumbprint=abc",
		"no scheme":          "kms_tang.endpoint=tang:80 kms_tang.thumbprint=abc",
		"credentials":        "kms_tang.endpoint=http://user:pass@tang kms_tang.thumbprint=abc",
		"query":              "kms_tang.endpoint=http://tang?x=1 kms_tang.thumbprint=abc",
		"fragment":           "kms_tang.endpoint=http://tang#x kms_tang.thumbprint=abc",
	}

	for name, cmdline := range tests {
		t.Run(name, func(t *testing.T) {
			if _, err := parseCmdline(cmdline); err == nil {
				t.Error("expected error")
			}
		})
	}
}

func TestSealWithoutData(t *testing.T) {
	s := newTestServer(t)

	_, err := s.Seal(t.Context(), &kms.Request{NodeUuid: "uuid"})
	if status.Code(err) != codes.InvalidArgument {
		t.Errorf("expected InvalidArgument, got %v", err)
	}
}

func TestUnsealInvalidData(t *testing.T) {
	s := newTestServer(t)

	tests := map[string]struct {
		data []byte
		code codes.Code
	}{
		"empty":        {nil, codes.InvalidArgument},
		"garbage":      {[]byte("garbage"), codes.InvalidArgument},
		"remote pin":   {fakeJWE(`{"clevis":{"pin":"remote"}}`), codes.InvalidArgument},
		"sss pin":      {fakeJWE(`{"clevis":{"pin":"sss"}}`), codes.InvalidArgument},
		"shadowed pin": {fakeJWE(`{"clevis":{"pin":"remote"},"CLEVIS":{"pin":"tang"}}`), codes.InvalidArgument},
		"invalid tang": {fakeJWE(`{"clevis":{"pin":"tang"}}`), codes.Internal},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			_, err := s.Unseal(t.Context(), &kms.Request{Data: tt.data, NodeUuid: "uuid"})
			if status.Code(err) != tt.code {
				t.Errorf("expected %v, got %v", tt.code, err)
			}
		})
	}
}

func newTestServer(t *testing.T) *server {
	t.Helper()

	s, err := newServer(&tangConfig{URL: "http://tang", Thumbprint: "abc"})
	if err != nil {
		t.Fatal(err)
	}

	return s
}

func fakeJWE(header string) []byte {
	return []byte(base64.RawURLEncoding.EncodeToString([]byte(header)) + "..AAAA.AAAA.AAAA")
}
