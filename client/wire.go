//go:build wireinject

// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package client

import (
	"fmt"
	"log/slog"

	"github.com/google/wire"
	"go.microcore.dev/runtime/log"
	"go.microcore.dev/runtime/messaging"
)

type Options struct {
	MessagingManager messaging.Manager
	ServiceToken     string
}

func Init(opts *Options) (Client, error) {
	wire.Build(
		newLogger,
		newClient,
	)
	return nil, nil
}

func newLogger() *slog.Logger {
	return log.New("audit/sdk/client")
}

func newClient(
	opts *Options,
	logger *slog.Logger,
) (Client, error) {
	client, err := NewClient(
		&Config{
			Logger:          logger,
			MessagingManager: opts.MessagingManager,
			ServiceToken:     opts.ServiceToken,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("new audit client: %w", err)
	}

	return client, nil
}
