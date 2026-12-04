// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iManageAgentEntitlementsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAction(v string) *ManageAgentEntitlementsRequest
	GetAction() *string
	SetEdition(v string) *ManageAgentEntitlementsRequest
	GetEdition() *string
	SetOperationId(v string) *ManageAgentEntitlementsRequest
	GetOperationId() *string
}

type ManageAgentEntitlementsRequest struct {
	// The entitlement operation. Valid values: `QUERY` (query), `UPGRADE` (upgrade), and `DOWNGRADE` (downgrade).
	//
	// This parameter is required.
	//
	// example:
	//
	// QUERY
	Action *string `json:"action,omitempty" xml:"action,omitempty"`
	// The target edition. Required for upgrades and downgrades.
	//
	// example:
	//
	// PROFESSIONAL
	Edition *string `json:"edition,omitempty" xml:"edition,omitempty"`
	// The idempotency key. Required for upgrades and downgrades. Retries for the same operation must reuse the original value. The value must be 1 to 64 characters in length and can contain letters, digits, periods (.), underscores (_), and hyphens (-).
	//
	// example:
	//
	// entitlement-change-001
	OperationId *string `json:"operationId,omitempty" xml:"operationId,omitempty"`
}

func (s ManageAgentEntitlementsRequest) String() string {
	return dara.Prettify(s)
}

func (s ManageAgentEntitlementsRequest) GoString() string {
	return s.String()
}

func (s *ManageAgentEntitlementsRequest) GetAction() *string {
	return s.Action
}

func (s *ManageAgentEntitlementsRequest) GetEdition() *string {
	return s.Edition
}

func (s *ManageAgentEntitlementsRequest) GetOperationId() *string {
	return s.OperationId
}

func (s *ManageAgentEntitlementsRequest) SetAction(v string) *ManageAgentEntitlementsRequest {
	s.Action = &v
	return s
}

func (s *ManageAgentEntitlementsRequest) SetEdition(v string) *ManageAgentEntitlementsRequest {
	s.Edition = &v
	return s
}

func (s *ManageAgentEntitlementsRequest) SetOperationId(v string) *ManageAgentEntitlementsRequest {
	s.OperationId = &v
	return s
}

func (s *ManageAgentEntitlementsRequest) Validate() error {
	return dara.Validate(s)
}
