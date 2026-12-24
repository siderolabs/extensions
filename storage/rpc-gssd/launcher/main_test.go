// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at http://mozilla.org/MPL/2.0/.

package main

import (
	"bytes"
	"encoding/base64"
	"os"
	"path/filepath"
	"testing"
)

func TestDecodeKeytab(t *testing.T) {
	want := bytes.Repeat([]byte{0x05, 0x02, 0x00, 0xff}, 40)
	encoded := base64.StdEncoding.EncodeToString(want)

	for name, content := range map[string]string{
		"single line": encoded + "\n",
		"wrapped":     encoded[:76] + "\n" + encoded[76:] + "\n",
	} {
		t.Run(name, func(t *testing.T) {
			src := filepath.Join(t.TempDir(), "keytab.b64")
			dst := filepath.Join(t.TempDir(), "keytab")

			if err := os.WriteFile(src, []byte(content), 0o600); err != nil {
				t.Fatal(err)
			}

			if err := decodeKeytab(src, dst); err != nil {
				t.Fatal(err)
			}

			got, err := os.ReadFile(dst)
			if err != nil {
				t.Fatal(err)
			}

			if !bytes.Equal(got, want) {
				t.Errorf("got %x, want %x", got, want)
			}
		})
	}
}

func TestDecodeKeytabInvalid(t *testing.T) {
	src := filepath.Join(t.TempDir(), "keytab.b64")

	if err := os.WriteFile(src, []byte("not base64!"), 0o600); err != nil {
		t.Fatal(err)
	}

	if err := decodeKeytab(src, filepath.Join(t.TempDir(), "keytab")); err == nil {
		t.Error("expected an error")
	}
}
