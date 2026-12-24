// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at http://mozilla.org/MPL/2.0/.

package main

import (
	"context"
	"log"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strings"
	"time"

	"github.com/cosi-project/runtime/pkg/safe"
	"github.com/cosi-project/runtime/pkg/state"
	"github.com/siderolabs/talos/pkg/machinery/client"
	"github.com/siderolabs/talos/pkg/machinery/constants"
	"github.com/siderolabs/talos/pkg/machinery/resources/block"
	"github.com/siderolabs/talos/pkg/machinery/role"
	"golang.org/x/sys/unix"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
)

// defaultExportTimeout bounds the shutdown `zpool export -a` so this PID 1 exits
// before Talos's fixed 10s SIGTERM->SIGKILL grace for extension services,
// leaving headroom for `zfs unmount -au`, the 1s WaitDelay, and a clean process
// exit so the containerd shim can unmount the /dev rbind in order. Override with
// the ZFS_EXPORT_TIMEOUT env var (a Go duration); 0 skips the export entirely
// (pre-v1.13.0 behavior, before #1028 added the export).
const defaultExportTimeout = 8 * time.Second

type volumeEvent = safe.WrappedStateEvent[*block.DiscoveredVolume]

func watchVolumes(ctx context.Context) (<-chan volumeEvent, error) {
	c, err := client.New(ctx,
		client.WithUnixSocket(constants.MachineSocketPath),
		client.WithGRPCDialOptions(grpc.WithTransportCredentials(insecure.NewCredentials())),
	)
	if err != nil {
		return nil, err
	}

	ctx = metadata.AppendToOutgoingContext(ctx, constants.APIAuthzRoleMetadataKey, string(role.Reader))
	events := make(chan volumeEvent)

	return events, safe.StateWatchKind(ctx, c.COSI, block.NewDiscoveredVolume(block.NamespaceName, "").Metadata(), events, state.WithBootstrapContents(true))
}

// importLateVolumes imports pools from volumes discovered after the initial import,
// until ctx is done.
func importLateVolumes(ctx context.Context, events <-chan volumeEvent) {
	importArgs := []string{"import", "-fal"}
	bootstrapped := false

	for {
		var event volumeEvent

		select {
		case <-ctx.Done():
			return
		case event = <-events:
		}

		switch event.Type() {
		case state.Created, state.Updated:
		case state.Bootstrapped:
			bootstrapped = true

			continue
		case state.Errored:
			log.Printf("zfs-service: volume watch error: %v\n", event.Error())

			continue
		default:
			continue
		}

		volume, err := event.Resource()
		// Skip zvols: the import is forced, and a pool on a zvol belongs to a VM.
		if err != nil || volume.TypedSpec().Name != "zfs" || strings.HasPrefix(volume.Metadata().ID(), "zd") {
			continue
		}

		if old, _ := event.Old(); old != nil && old.TypedSpec().Name == "zfs" {
			continue
		}

		// ZFS remembers the path, so prefer the stable name of device mapper volumes.
		if name, err := os.ReadFile(filepath.Join(volume.TypedSpec().DevicePath, "dm/name")); err == nil {
			importArgs = append(importArgs, "-d", "/dev/mapper/"+strings.TrimSpace(string(name)))
		}

		importArgs = append(importArgs, "-d", volume.TypedSpec().DevPath)

		if !bootstrapped {
			continue // covered by the initial import
		}

		// A mirror or raidz is imported without its late disks, reopen brings them online.
		for _, args := range [][]string{importArgs, {"reopen"}} {
			cmd := exec.CommandContext(ctx, "/usr/local/sbin/zpool", args...)
			cmd.Stdout = os.Stdout
			cmd.Stderr = os.Stderr
			if err := cmd.Run(); err != nil {
				log.Printf("zfs-service: zpool %s error: %v\n", args[0], err)
			}
		}
	}
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), unix.SIGINT, unix.SIGTERM)
	defer stop()

	events, err := watchVolumes(ctx)
	if err != nil {
		// not fatal, the initial import should still run
		log.Printf("zfs-service: volume watch error: %v\n", err)
	}

	cmd := exec.Command("/usr/local/sbin/zpool", "import", "-fal")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		log.Fatalf("zfs-service: zpool import error: %v\n", err)
	}

	importLateVolumes(ctx, events)

	cmd = exec.Command("/usr/local/sbin/zfs", "unmount", "-au")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		log.Fatalf("zfs-service: zfs unmount error: %v\n", err)
	}

	// ZFS_EXPORT_TIMEOUT overrides the bound; 0 skips the export entirely.
	timeout := defaultExportTimeout
	if v := os.Getenv("ZFS_EXPORT_TIMEOUT"); v != "" {
		d, err := time.ParseDuration(v)
		if err != nil {
			log.Printf("zfs-service: invalid ZFS_EXPORT_TIMEOUT %q: %v; using %s\n", v, err, timeout)
		} else {
			timeout = d
		}
	}

	if timeout == 0 {
		log.Printf("zfs-service: ZFS_EXPORT_TIMEOUT=0, skipping zpool export; pools will be re-imported on next boot\n")

		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	cmd = exec.CommandContext(ctx, "/usr/local/sbin/zpool", "export", "-a")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.WaitDelay = time.Second

	if err := cmd.Run(); err != nil {
		// Do NOT log.Fatalf: a non-zero exit blocks the containerd shim from
		// unmounting the /dev rbind, which wedges shutdown for ~20 minutes.
		// Un-exported pools are recovered next boot by `zpool import -fal`.
		log.Printf("zfs-service: zpool export did not finish within %s: %v; leaving pools for boot-time import\n", timeout, err)
	}
}
