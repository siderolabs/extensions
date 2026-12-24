// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at http://mozilla.org/MPL/2.0/.

package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// fakeZerotier prints its argument like zerotier-one does, and accepts only the identity "valid:0:public:private".
const fakeZerotier = `#!/bin/sh
if [ "$(cat "$3")" = "valid:0:public:private" ]; then
  echo "$3 is a valid identity"
else
  echo "$3 FAILED validation." >&2
  exit 1
fi
`

func TestValidateIdentityDoesNotPrintSecret(t *testing.T) {
	for _, tt := range []struct {
		name     string
		identity string
		message  string
		wantErr  bool
	}{
		{name: "valid", identity: "valid:0:public:private", message: "is a valid identity"},
		{name: "invalid", identity: "invalid:0:public:private", message: "FAILED validation", wantErr: true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()

			binPath := filepath.Join(dir, "zerotier-one")
			if err := os.WriteFile(binPath, []byte(fakeZerotier), 0o755); err != nil {
				t.Fatal(err)
			}

			output, err := os.Create(filepath.Join(dir, "output"))
			if err != nil {
				t.Fatal(err)
			}

			oldBinPath, oldStdout, oldStderr := zerotierBinPath, os.Stdout, os.Stderr
			zerotierBinPath, os.Stdout, os.Stderr = binPath, output, output

			err = validateIdentity(tt.identity)

			zerotierBinPath, os.Stdout, os.Stderr = oldBinPath, oldStdout, oldStderr

			if closeErr := output.Close(); closeErr != nil {
				t.Fatal(closeErr)
			}

			if (err != nil) != tt.wantErr {
				t.Errorf("error = %v, wantErr %v", err, tt.wantErr)
			}

			got, err := os.ReadFile(output.Name())
			if err != nil {
				t.Fatal(err)
			}

			if strings.Contains(string(got), "private") {
				t.Errorf("output contains the private key: %s", got)
			}

			if !strings.Contains(string(got), tt.message) {
				t.Errorf("output does not contain %q: %s", tt.message, got)
			}
		})
	}
}
