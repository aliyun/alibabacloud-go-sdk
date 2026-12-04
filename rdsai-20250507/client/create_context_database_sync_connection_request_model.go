// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateContextDatabaseSyncConnectionRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAuthKind(v string) *CreateContextDatabaseSyncConnectionRequest
	GetAuthKind() *string
	SetClientToken(v string) *CreateContextDatabaseSyncConnectionRequest
	GetClientToken() *string
	SetDisplayName(v string) *CreateContextDatabaseSyncConnectionRequest
	GetDisplayName() *string
	SetEgressAllowlist(v []*string) *CreateContextDatabaseSyncConnectionRequest
	GetEgressAllowlist() []*string
	SetPluginId(v string) *CreateContextDatabaseSyncConnectionRequest
	GetPluginId() *string
	SetSourceDomain(v string) *CreateContextDatabaseSyncConnectionRequest
	GetSourceDomain() *string
	SetWorkspaceId(v string) *CreateContextDatabaseSyncConnectionRequest
	GetWorkspaceId() *string
}

type CreateContextDatabaseSyncConnectionRequest struct {
	// The authorization method. Valid values: app, pasted-url, static-secret, and none.
	//
	// This parameter is required.
	//
	// example:
	//
	// app
	AuthKind *string `json:"AuthKind,omitempty" xml:"AuthKind,omitempty"`
	// The idempotence token.
	//
	// example:
	//
	// sync-connection-20260923-001
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// The display name.
	//
	// This parameter is required.
	//
	// example:
	//
	// R&D Team DingTalk Data Source
	DisplayName *string `json:"DisplayName,omitempty" xml:"DisplayName,omitempty"`
	// The connection-level additional outbound whitelist used to allow other HTTPS origins required for the plugin to access the instance. Elements must be HTTPS origins without paths, query parameters, or fragments, with a maximum of 20 entries. The host must resolve to a public IP address. Passing an empty array indicates no additions. This parameter can only be submitted when the plugin returns UserEgressAllowlist=true.
	EgressAllowlist []*string `json:"EgressAllowlist,omitempty" xml:"EgressAllowlist,omitempty" type:"Repeated"`
	// The plugin ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// dingtalk
	PluginId *string `json:"PluginId,omitempty" xml:"PluginId,omitempty"`
	// The base URL of the private deployment instance, which can include a subpath such as https://kb.example.com/wiki. This parameter is required when the plugin returns UserSourceDomain=true. Only HTTPS absolute addresses are supported. The host must be a publicly accessible domain name, not an IP address or a wildcard. The URL cannot contain user information, query parameters, or fragments. This parameter cannot be modified after creation.
	//
	// example:
	//
	// https://kb.example.com/wiki
	SourceDomain *string `json:"SourceDomain,omitempty" xml:"SourceDomain,omitempty"`
	// The workspace ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// ws-as1llqmkol****
	WorkspaceId *string `json:"WorkspaceId,omitempty" xml:"WorkspaceId,omitempty"`
}

func (s CreateContextDatabaseSyncConnectionRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateContextDatabaseSyncConnectionRequest) GoString() string {
	return s.String()
}

func (s *CreateContextDatabaseSyncConnectionRequest) GetAuthKind() *string {
	return s.AuthKind
}

func (s *CreateContextDatabaseSyncConnectionRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *CreateContextDatabaseSyncConnectionRequest) GetDisplayName() *string {
	return s.DisplayName
}

func (s *CreateContextDatabaseSyncConnectionRequest) GetEgressAllowlist() []*string {
	return s.EgressAllowlist
}

func (s *CreateContextDatabaseSyncConnectionRequest) GetPluginId() *string {
	return s.PluginId
}

func (s *CreateContextDatabaseSyncConnectionRequest) GetSourceDomain() *string {
	return s.SourceDomain
}

func (s *CreateContextDatabaseSyncConnectionRequest) GetWorkspaceId() *string {
	return s.WorkspaceId
}

func (s *CreateContextDatabaseSyncConnectionRequest) SetAuthKind(v string) *CreateContextDatabaseSyncConnectionRequest {
	s.AuthKind = &v
	return s
}

func (s *CreateContextDatabaseSyncConnectionRequest) SetClientToken(v string) *CreateContextDatabaseSyncConnectionRequest {
	s.ClientToken = &v
	return s
}

func (s *CreateContextDatabaseSyncConnectionRequest) SetDisplayName(v string) *CreateContextDatabaseSyncConnectionRequest {
	s.DisplayName = &v
	return s
}

func (s *CreateContextDatabaseSyncConnectionRequest) SetEgressAllowlist(v []*string) *CreateContextDatabaseSyncConnectionRequest {
	s.EgressAllowlist = v
	return s
}

func (s *CreateContextDatabaseSyncConnectionRequest) SetPluginId(v string) *CreateContextDatabaseSyncConnectionRequest {
	s.PluginId = &v
	return s
}

func (s *CreateContextDatabaseSyncConnectionRequest) SetSourceDomain(v string) *CreateContextDatabaseSyncConnectionRequest {
	s.SourceDomain = &v
	return s
}

func (s *CreateContextDatabaseSyncConnectionRequest) SetWorkspaceId(v string) *CreateContextDatabaseSyncConnectionRequest {
	s.WorkspaceId = &v
	return s
}

func (s *CreateContextDatabaseSyncConnectionRequest) Validate() error {
	return dara.Validate(s)
}
