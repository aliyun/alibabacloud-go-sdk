// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateContextDatabaseSyncConnectionShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClientToken(v string) *UpdateContextDatabaseSyncConnectionShrinkRequest
	GetClientToken() *string
	SetConnectionId(v string) *UpdateContextDatabaseSyncConnectionShrinkRequest
	GetConnectionId() *string
	SetDisplayName(v string) *UpdateContextDatabaseSyncConnectionShrinkRequest
	GetDisplayName() *string
	SetEgressAllowlistShrink(v string) *UpdateContextDatabaseSyncConnectionShrinkRequest
	GetEgressAllowlistShrink() *string
	SetWorkspaceId(v string) *UpdateContextDatabaseSyncConnectionShrinkRequest
	GetWorkspaceId() *string
}

type UpdateContextDatabaseSyncConnectionShrinkRequest struct {
	// The idempotency token.
	//
	// example:
	//
	// sync-connection-20260923-001
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// The connection ID, which is a system-generated UUID.
	//
	// This parameter is required.
	//
	// example:
	//
	// 550e8400-e29b-41d4-a716-446655440000
	ConnectionId *string `json:"ConnectionId,omitempty" xml:"ConnectionId,omitempty"`
	// The display name.
	//
	// example:
	//
	// R&D team DingTalk datasource
	DisplayName *string `json:"DisplayName,omitempty" xml:"DisplayName,omitempty"`
	// The connection-level additional egress whitelist. Pass an empty array to clear the user configuration. Elements must be bare HTTPS origins without paths, query parameters, or fragments. A maximum of 20 elements are allowed, and the host must resolve to a public IP address. The origins are merged back into the SourceDomain origins upon saving. You must specify at least one of this field and DisplayName. This field can be modified only when the plugin supports UserEgressAllowlist.
	EgressAllowlistShrink *string `json:"EgressAllowlist,omitempty" xml:"EgressAllowlist,omitempty"`
	// The workspace ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// ws-as1llqmkol****
	WorkspaceId *string `json:"WorkspaceId,omitempty" xml:"WorkspaceId,omitempty"`
}

func (s UpdateContextDatabaseSyncConnectionShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateContextDatabaseSyncConnectionShrinkRequest) GoString() string {
	return s.String()
}

func (s *UpdateContextDatabaseSyncConnectionShrinkRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *UpdateContextDatabaseSyncConnectionShrinkRequest) GetConnectionId() *string {
	return s.ConnectionId
}

func (s *UpdateContextDatabaseSyncConnectionShrinkRequest) GetDisplayName() *string {
	return s.DisplayName
}

func (s *UpdateContextDatabaseSyncConnectionShrinkRequest) GetEgressAllowlistShrink() *string {
	return s.EgressAllowlistShrink
}

func (s *UpdateContextDatabaseSyncConnectionShrinkRequest) GetWorkspaceId() *string {
	return s.WorkspaceId
}

func (s *UpdateContextDatabaseSyncConnectionShrinkRequest) SetClientToken(v string) *UpdateContextDatabaseSyncConnectionShrinkRequest {
	s.ClientToken = &v
	return s
}

func (s *UpdateContextDatabaseSyncConnectionShrinkRequest) SetConnectionId(v string) *UpdateContextDatabaseSyncConnectionShrinkRequest {
	s.ConnectionId = &v
	return s
}

func (s *UpdateContextDatabaseSyncConnectionShrinkRequest) SetDisplayName(v string) *UpdateContextDatabaseSyncConnectionShrinkRequest {
	s.DisplayName = &v
	return s
}

func (s *UpdateContextDatabaseSyncConnectionShrinkRequest) SetEgressAllowlistShrink(v string) *UpdateContextDatabaseSyncConnectionShrinkRequest {
	s.EgressAllowlistShrink = &v
	return s
}

func (s *UpdateContextDatabaseSyncConnectionShrinkRequest) SetWorkspaceId(v string) *UpdateContextDatabaseSyncConnectionShrinkRequest {
	s.WorkspaceId = &v
	return s
}

func (s *UpdateContextDatabaseSyncConnectionShrinkRequest) Validate() error {
	return dara.Validate(s)
}
