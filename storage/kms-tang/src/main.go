// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at http://mozilla.org/MPL/2.0/.

package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net"
	"net/url"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/siderolabs/kms-client/api/kms"
	"google.golang.org/grpc"
)

const (
	listenAddress   = "127.0.0.1:4050"
	endpointParam   = "kms_tang.endpoint"
	thumbprintParam = "kms_tang.thumbprint"
	cmdlinePath     = "/proc/cmdline"
)

func main() {
	if err := run(); err != nil {
		log.Fatalf("kms-tang failed: %v", err)
	}
}

func run() error {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	cmdline, err := os.ReadFile(cmdlinePath)
	if err != nil {
		return err
	}

	cfg, err := parseCmdline(string(cmdline))
	if err != nil {
		return err
	}

	srv, err := newServer(cfg)
	if err != nil {
		return err
	}

	lis, err := net.Listen("tcp", listenAddress)
	if err != nil {
		return err
	}

	grpcServer := grpc.NewServer()
	kms.RegisterKMSServiceServer(grpcServer, srv)

	go func() {
		<-ctx.Done()
		grpcServer.GracefulStop()
	}()

	log.Printf("serving on %s, tang %s", listenAddress, cfg.URL)

	err = grpcServer.Serve(lis)
	if err != nil && !errors.Is(err, grpc.ErrServerStopped) {
		return err
	}

	return nil
}

func parseCmdline(cmdline string) (*tangConfig, error) {
	cfg := &tangConfig{}

	for _, field := range strings.Fields(cmdline) {
		key, value, _ := strings.Cut(field, "=")

		switch key {
		case endpointParam:
			cfg.URL = strings.TrimRight(value, "/")
		case thumbprintParam:
			cfg.Thumbprint = value
		}
	}

	if cfg.URL == "" || cfg.Thumbprint == "" {
		return nil, fmt.Errorf("kernel args %s and %s are required", endpointParam, thumbprintParam)
	}

	if !isTangURL(cfg.URL) {
		return nil, fmt.Errorf("%s must be an http:// URL without credentials, query or fragment, got %q", endpointParam, cfg.URL)
	}

	return cfg, nil
}

func isTangURL(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil {
		return false
	}

	return u.Scheme == "http" && u.Host != "" && u.User == nil && !strings.ContainsAny(raw, "?#")
}
