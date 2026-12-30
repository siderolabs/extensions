// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at http://mozilla.org/MPL/2.0/.

package main

import (
	"context"
	"encoding/json"
	"log"

	"github.com/anatol/clevis.go"
	"github.com/lestrrat-go/jwx/v3/jwe"
	"github.com/siderolabs/kms-client/api/kms"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const tangPin = "tang"

type tangConfig struct {
	URL        string `json:"url"`
	Thumbprint string `json:"thp"`
}

type server struct {
	kms.UnimplementedKMSServiceServer

	config string
}

func newServer(cfg *tangConfig) (*server, error) {
	config, err := json.Marshal(cfg)
	if err != nil {
		return nil, err
	}

	return &server{config: string(config)}, nil
}

func (s *server) Seal(_ context.Context, req *kms.Request) (*kms.Response, error) {
	if len(req.Data) == 0 {
		return nil, status.Error(codes.InvalidArgument, "data is required")
	}

	log.Printf("sealing for node %q", req.NodeUuid)

	encrypted, err := clevis.Encrypt(req.Data, tangPin, s.config)
	if err != nil {
		return nil, internalError("seal", err)
	}

	return &kms.Response{Data: encrypted}, nil
}

func (s *server) Unseal(_ context.Context, req *kms.Request) (*kms.Response, error) {
	if !isTangJWE(req.Data) {
		return nil, status.Error(codes.InvalidArgument, "data must be a clevis tang JWE")
	}

	log.Printf("unsealing for node %q", req.NodeUuid)

	decrypted, err := clevis.Decrypt(req.Data)
	if err != nil {
		return nil, internalError("unseal", err)
	}

	return &kms.Response{Data: decrypted}, nil
}

// isTangJWE rejects other clevis pins, which clevis.Decrypt would otherwise run.
// It parses the header with jwx, as clevis does, so both see the same pin.
func isTangJWE(data []byte) bool {
	msg, err := jwe.Parse(data)
	if err != nil {
		return false
	}

	var raw json.RawMessage
	if err := msg.ProtectedHeaders().Get("clevis", &raw); err != nil {
		return false
	}

	var node struct {
		Pin string `json:"pin"`
	}

	if err := json.Unmarshal(raw, &node); err != nil {
		return false
	}

	return node.Pin == tangPin
}

func internalError(op string, err error) error {
	log.Printf("%s failed: %v", op, err)

	return status.Errorf(codes.Internal, "%s failed: %v", op, err)
}
