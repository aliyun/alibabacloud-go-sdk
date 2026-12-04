// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateContextDatabaseSyncConnectionRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClientToken(v string) *UpdateContextDatabaseSyncConnectionRequest
	GetClientToken() *string
	SetConnectionId(v string) *UpdateContextDatabaseSyncConnectionRequest
	GetConnectionId() *string
	SetDisplayName(v string) *UpdateContextDatabaseSyncConnectionRequest
	GetDisplayName() *string
	SetEgressAllowlist(v []*string) *UpdateContextDatabaseSyncConnectionRequest
	GetEgressAllowlist() []*string
	SetWorkspaceId(v string) *UpdateContextDatabaseSyncConnectionRequest
	GetWorkspaceId() *string
}

type UpdateContextDatabaseSyncConnectionRequest struct {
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
	EgressAllowlist []*string `json:"EgressAllowlist,omitempty" xml:"EgressAllowlist,omitempty" type:"Repeated"`
	// The workspace ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// ws-as1llqmkol****
	WorkspaceId *string `json:"WorkspaceId,omitempty" xml:"WorkspaceId,omitempty"`
}

func (s UpdateContextDatabaseSyncConnectionRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateContextDatabaseSyncConnectionRequest) GoString() string {
	return s.String()
}

func (s *UpdateContextDatabaseSyncConnectionRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *UpdateContextDatabaseSyncConnectionRequest) GetConnectionId() *string {
	return s.ConnectionId
}

func (s *UpdateContextDatabaseSyncConnectionRequest) GetDisplayName() *string {
	return s.DisplayName
}

func (s *UpdateContextDatabaseSyncConnectionRequest) GetEgressAllowlist() []*string {
	return s.EgressAllowlist
}

func (s *UpdateContextDatabaseSyncConnectionRequest) GetWorkspaceId() *string {
	return s.WorkspaceId
}

func (s *UpdateContextDatabaseSyncConnectionRequest) SetClientToken(v string) *UpdateContextDatabaseSyncConnectionRequest {
	s.ClientToken = &v
	return s
}

func (s *UpdateContextDatabaseSyncConnectionRequest) SetConnectionId(v string) *UpdateContextDatabaseSyncConnectionRequest {
	s.ConnectionId = &v
	return s
}

func (s *UpdateContextDatabaseSyncConnectionRequest) SetDisplayName(v string) *UpdateContextDatabaseSyncConnectionRequest {
	s.DisplayName = &v
	return s
}

func (s *UpdateContextDatabaseSyncConnectionRequest) SetEgressAllowlist(v []*string) *UpdateContextDatabaseSyncConnectionRequest {
	s.EgressAllowlist = v
	return s
}

func (s *UpdateContextDatabaseSyncConnectionRequest) SetWorkspaceId(v string) *UpdateContextDatabaseSyncConnectionRequest {
	s.WorkspaceId = &v
	return s
}

func (s *UpdateContextDatabaseSyncConnectionRequest) Validate() error {
	return dara.Validate(s)
}
