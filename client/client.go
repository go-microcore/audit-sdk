// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package client

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/google/uuid"
	auditservicev1 "go.microcore.dev/audit-contract/gen/microcore/audit/service/v1"
	authcontext "go.microcore.dev/auth-sdk/context"
	controllercontext "go.microcore.dev/controller-sdk/context"
	"go.microcore.dev/runtime/messaging"
	grpcserver "go.microcore.dev/runtime/transport/grpc/server"
	"go.opentelemetry.io/otel/trace"
	"google.golang.org/protobuf/types/known/structpb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type (
	// Client defines the interface for the audit client.
	Client interface {
		Log(
			ctx context.Context,
			data *WriteData,
		)

		Write(
			ctx context.Context,
			data *WriteData,
		) error
	}

	// Config provides audit client configuration.
	Config struct {
		Logger           *slog.Logger
		MessagingManager messaging.Manager
		ServiceToken     string
	}

	client struct {
		logger           *slog.Logger
		messagingManager messaging.Manager
		serviceToken     string
	}
)

const (
	auditServiceName = "Audit"
)

// NewClient creates a new audit client.
func NewClient(
	config *Config,
) (Client, error) { //nolint:iface // keep interface as abstraction
	// Validate
	if config == nil {
		return nil, errors.New("config is nil")
	}

	if config.MessagingManager == nil {
		return nil, errors.New("messaging is nil")
	}

	if strings.TrimSpace(config.ServiceToken) == "" {
		return nil, errors.New("service token is empty")
	}

	return &client{
		logger:           config.Logger,
		messagingManager: config.MessagingManager,
		serviceToken:     config.ServiceToken,
	}, nil
}

// Write log record.
func (c *client) Log(
	ctx context.Context,
	data *WriteData,
) {
	if err := c.Write(ctx, data); err != nil {
		c.logger.ErrorContext(
			ctx,
			"write",
			slog.Any("error", err),
		)
	}
}

// Write log record.
func (c *client) Write(
	ctx context.Context,
	data *WriteData,
) error {
	if data == nil {
		return errors.New("data is nil")
	}

	// Operation
	operation := data.Operation
	if operation == nil {
		var err error

		operation, err = c.operation(ctx)
		if err != nil {
			return fmt.Errorf("operation: %w", err)
		}
	}

	// Actor
	var (
		actorType auditservicev1.Log_Actor_Type
		actorID   *string
	)

	if data.Actor == nil {
		actorType, actorID = c.actor(ctx)
	} else {
		actorType = data.Actor.Type
		actorID = &data.Actor.ID
	}

	// Metadata
	metadata, err := structpb.NewStruct(data.Metadata)
	if err != nil {
		return fmt.Errorf("map audit metadata: %w", err)
	}

	// Result
	result, err := structpb.NewStruct(data.Result)
	if err != nil {
		return fmt.Errorf("map audit result: %w", err)
	}

	// Trace
	traceID, spanID := c.trace(ctx)

	// Client
	client, err := c.client(ctx)
	if err != nil {
		return fmt.Errorf("client: %w", err)
	}

	// Publish message
	if err := c.messagingManager.Publish(
		ctx,
		auditServiceName,
		messaging.Message{
			Descriptor: messaging.Descriptor{
				Namespace: "Logs",
				Resource:  "Log",
				Action:    "Create",
			},
			Headers: messaging.Headers{
				"authorization": "Bearer " + c.serviceToken,
			},
			Body: &auditservicev1.CreateLogRequest{
				Id:            uuid.New().String(),
				Created:       timestamppb.New(time.Now()),
				ActorType:     actorType,
				ActorId:       actorID,
				Service:       operation.Service,
				Namespace:     operation.Namespace,
				Resource:      operation.Resource,
				Action:        operation.Action,
				Metadata:      metadata,
				ResultStatus:  c.status(data.Status),
				ResultDetails: result,
				Client:        client,
				TraceId:       traceID,
				SpanId:        spanID,
			},
		},
	); err != nil {
		return fmt.Errorf("publish message: %w", err)
	}

	return nil
}

func (c *client) status(status Status) auditservicev1.Log_Result_Status {
	switch status {
	case StatusSuccess:
		return auditservicev1.Log_Result_LOG_RESULT_STATUS_SUCCESS
	case StatusError:
		return auditservicev1.Log_Result_LOG_RESULT_STATUS_ERROR
	default:
		return auditservicev1.Log_Result_LOG_RESULT_STATUS_UNSPECIFIED
	}
}

func (c *client) trace(ctx context.Context) (traceID *string, spanID *string) {
	span := trace.SpanContextFromContext(ctx)

	if !span.IsValid() {
		return nil, nil
	}

	return new(span.TraceID().String()), new(span.SpanID().String())
}

func (c *client) actor(ctx context.Context) (auditservicev1.Log_Actor_Type, *string) {
	actor := authcontext.GetActor(ctx)
	if actor == nil {
		return auditservicev1.Log_Actor_LOG_ACTOR_TYPE_UNSPECIFIED, nil
	}

	switch actor.Type {
	case authcontext.ActorTypeAccount:
		return auditservicev1.Log_Actor_LOG_ACTOR_TYPE_ACCOUNT, &actor.ID
	case authcontext.ActorTypeService:
		return auditservicev1.Log_Actor_LOG_ACTOR_TYPE_SERVICE, &actor.ID
	default:
		return auditservicev1.Log_Actor_LOG_ACTOR_TYPE_UNSPECIFIED, nil
	}
}

func (c *client) client(ctx context.Context) (*structpb.Struct, error) {
	data, ok := grpcserver.GetClientInfo(ctx)
	if !ok || data == nil {
		//nolint:nilnil // Client info is optional.
		return nil, nil
	}

	client, err := structpb.NewStruct(
		map[string]any{
			"ip":              data.IP,
			"country":         data.Country,
			"region":          data.Region,
			"city":            data.City,
			"user_agent":      data.UserAgent,
			"os_full_name":    data.OsFullName,
			"os_name":         data.OsName,
			"os_version":      data.OsVersion,
			"platform":        data.Platform,
			"model":           data.Model,
			"browser_name":    data.BrowserName,
			"browser_version": data.BrowserVersion,
			"engine_name":     data.EngineName,
			"engine_version":  data.EngineVersion,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("map: %w", err)
	}

	return client, nil
}

func (c *client) operation(ctx context.Context) (*Operation, error) {
	data, ok := controllercontext.GetContext(ctx)
	if !ok || data == nil {
		return nil, errors.New("not set")
	}

	return &Operation{
		Service:   data.Service,
		Namespace: data.Namespace,
		Resource:  data.Resource,
		Action:    data.Action,
	}, nil
}
