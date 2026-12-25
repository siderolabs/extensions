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
	"regexp"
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

// defaultExportTimeout bounds the shutdown `zpool export -a`, counted from the
// SIGTERM, so this PID 1 exits before Talos's fixed 10s SIGTERM->SIGKILL grace
// for extension services, leaving headroom for the 1s WaitDelay, and a clean process
// exit so the containerd shim can unmount the /dev rbind in order. Override with
// the ZFS_EXPORT_TIMEOUT env var (a Go duration); 0 skips the export entirely
// (pre-v1.13.0 behavior, before #1028 added the export).
const defaultExportTimeout = 8 * time.Second

var poolGUID = regexp.MustCompile(`(?m)^ {4}pool_guid: (\d+)$`)

const (
	// settleDelay is how long to wait for more disks of a pool after a late one,
	// so that a mirror or raidz isn't imported degraded.
	settleDelay = 5 * time.Second

	watchRetryDelay = 10 * time.Second
)

// importLateVolumes imports pools that the initial import missed, until the watch fails
// or ctx is done. Each watch starts with all current volumes.
func importLateVolumes(ctx context.Context) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	c, err := client.New(ctx,
		client.WithUnixSocket(constants.MachineSocketPath),
		client.WithGRPCDialOptions(grpc.WithTransportCredentials(insecure.NewCredentials())),
	)
	if err != nil {
		return err
	}
	defer c.Close() //nolint:errcheck

	events := make(chan safe.WrappedStateEvent[*block.DiscoveredVolume])

	if err := safe.StateWatchKind(
		metadata.AppendToOutgoingContext(ctx, constants.APIAuthzRoleMetadataKey, string(role.Reader)),
		c.COSI, block.NewDiscoveredVolume(block.NamespaceName, "").Metadata(), events, state.WithBootstrapContents(true),
	); err != nil {
		return err
	}

	pending := map[string]string{} // volume ID to device

	var settled <-chan time.Time

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-settled:
			importPools(ctx, pending)
			clear(pending)
		case event := <-events:
			if event.Type() == state.Errored {
				return event.Error()
			}

			volume, err := event.Resource()
			if err != nil {
				continue // no volume, e.g. bootstrapped
			}

			id := volume.Metadata().ID()

			// Skip zvols: a pool on a zvol belongs to a VM.
			if event.Type() == state.Destroyed || volume.TypedSpec().Name != "zfs" || strings.HasPrefix(id, "zd") {
				delete(pending, id)

				continue
			}

			if old, err := event.Old(); err == nil && old.TypedSpec().Name == "zfs" {
				continue // not new
			}

			pending[id] = volume.TypedSpec().DevPath
			settled = time.After(settleDelay)
		}
	}
}

// importPools imports the pools found on the devices. If a pool is already imported
// without some of its disks, it is reopened to bring them online.
func importPools(ctx context.Context, devices map[string]string) {
	seen := map[string]bool{}

	for _, device := range devices {
		label, err := exec.CommandContext(ctx, "/usr/local/sbin/zdb", "-l", device).Output()
		if err != nil {
			log.Printf("zfs-service: zdb -l %s error: %v\n", device, err)
		}

		match := poolGUID.FindSubmatch(label)
		if match == nil {
			continue
		}

		guid := string(match[1])
		if seen[guid] {
			continue // another disk of the same pool
		}

		seen[guid] = true

		imported, err := exec.CommandContext(ctx, "/usr/local/sbin/zpool", "list", "-H", "-o", "guid,name,health").Output()
		if err != nil {
			log.Printf("zfs-service: zpool list error: %v\n", err)
		}

		// No -f: the pool may be in use by another host, or by a VM on this one.
		args := []string{"import", "-l", guid}

		for line := range strings.Lines(string(imported)) {
			pool := strings.Split(strings.TrimSpace(line), "\t")
			if len(pool) != 3 || pool[0] != guid {
				continue
			}

			args = nil

			if pool[2] == "DEGRADED" {
				args = []string{"reopen", pool[1]}
			}
		}

		if args == nil {
			continue
		}

		cmd := exec.CommandContext(ctx, "/usr/local/sbin/zpool", args...)
		// The blkid cache has stale entries if a device name is reused.
		cmd.Env = append(os.Environ(), "BLKID_FILE=/dev/null")
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err != nil {
			log.Printf("zfs-service: zpool %s error: %v\n", strings.Join(args, " "), err)
		}
	}
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), unix.SIGINT, unix.SIGTERM)
	defer stop()

	cmd := exec.Command("/usr/local/sbin/zpool", "import", "-fal")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		log.Fatalf("zfs-service: zpool import error: %v\n", err)
	}

	importsStopped := make(chan struct{})

	go func() {
		defer close(importsStopped)

		for ctx.Err() == nil {
			log.Printf("zfs-service: volume watch stopped: %v\n", importLateVolumes(ctx))

			select {
			case <-ctx.Done():
			case <-time.After(watchRetryDelay):
			}
		}
	}()

	<-ctx.Done()

	stopping := time.Now()

	select {
	case <-importsStopped:
	case <-time.After(time.Second):
		log.Printf("zfs-service: late zpool import still running, not waiting for it\n")
	}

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

	ctx, cancel := context.WithDeadline(context.Background(), stopping.Add(timeout))
	defer cancel()

	cmd = exec.CommandContext(ctx, "/usr/local/sbin/zpool", "export", "-a")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.WaitDelay = time.Second

	if err := cmd.Run(); err != nil {
		// Do NOT log.Fatalf: a non-zero exit blocks the containerd shim from
		// unmounting the /dev rbind, which wedges shutdown for ~20 minutes.
		// Un-exported pools are recovered next boot by `zpool import -fal`.
		log.Printf("zfs-service: zpool export did not finish within %s of the shutdown: %v; leaving pools for boot-time import\n", timeout, err)
	}
}
