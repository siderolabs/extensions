// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at http://mozilla.org/MPL/2.0/.

// Package main prepares the container of the rpc-gssd extension service and starts rpc.gssd.
package main

import (
	"encoding/base64"
	"errors"
	"fmt"
	"os"
	"strings"
	"syscall"
)

const (
	gssdPath      = "/usr/sbin/rpc.gssd"
	encodedKeytab = "/etc/krb5.keytab.b64"

	// stateDir is on tmpfs, so the decoded keytab and the credentials are not written to disk.
	stateDir = "/run/rpc-gssd"
	keytab   = stateDir + "/krb5.keytab"
	pipefs   = stateDir + "/rpc_pipefs"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "start rpc.gssd: %v\n", err)

		os.Exit(1)
	}
}

func run() error {
	// The kernel has one rpc_pipefs per network namespace. Extension services share the
	// network namespace of the host, so this is the one used by NFS mounts of the host.
	if err := os.MkdirAll(pipefs, 0o755); err != nil {
		return fmt.Errorf("create rpc_pipefs mountpoint: %w", err)
	}

	flags := uintptr(syscall.MS_NODEV | syscall.MS_NOEXEC | syscall.MS_NOSUID)

	if err := syscall.Mount("rpc_pipefs", pipefs, "rpc_pipefs", flags, ""); err != nil && !errors.Is(err, syscall.EBUSY) {
		return fmt.Errorf("mount rpc_pipefs: %w", err)
	}

	if err := decodeKeytab(encodedKeytab, keytab); err != nil {
		return fmt.Errorf("decode keytab: %w", err)
	}

	return syscall.Exec(gssdPath, []string{gssdPath, "-f", "-p", pipefs, "-k", keytab, "-d", stateDir}, os.Environ())
}

// decodeKeytab writes the base64-encoded keytab at src to dst.
//
// A keytab is binary, but the files of an ExtensionServiceConfig can only contain text.
func decodeKeytab(src, dst string) error {
	encoded, err := os.ReadFile(src)
	if err != nil {
		return err
	}

	decoded, err := base64.StdEncoding.DecodeString(strings.TrimSpace(string(encoded)))
	if err != nil {
		return err
	}

	return os.WriteFile(dst, decoded, 0o600)
}
