// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package client

import (
	auditservicev1 "go.microcore.dev/audit-contract/gen/microcore/audit/service/v1"
)

type (
	// WriteData contains the data required to create an audit log.
	WriteData struct {
		Operation *Operation
		Actor     *Actor
		Metadata  map[string]any
		Status    Status
		Result    map[string]any
	}

	// Operation identifies the service operation being audited.
	Operation struct {
		Service   string
		Namespace string
		Resource  string
		Action    string
	}

	// Actor identifies the entity that performed the operation.
	Actor struct {
		Type auditservicev1.Log_Actor_Type
		ID   string
	}

	// Status represents the result status of an audit log.
	Status string
)

const (
	// StatusSuccess indicates that the operation completed successfully.
	StatusSuccess Status = "success"

	// StatusError indicates that the operation failed.
	StatusError Status = "error"
)
