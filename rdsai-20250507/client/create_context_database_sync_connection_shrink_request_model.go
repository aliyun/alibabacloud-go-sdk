// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateContextDatabaseSyncConnectionShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAuthKind(v string) *CreateContextDatabaseSyncConnectionShrinkRequest
	GetAuthKind() *string
	SetClientToken(v string) *CreateContextDatabaseSyncConnectionShrinkRequest
	GetClientToken() *string
	SetDisplayName(v string) *CreateContextDatabaseSyncConnectionShrinkRequest
	GetDisplayName() *string
	SetEgressAllowlistShrink(v string) *CreateContextDatabaseSyncConnectionShrinkRequest
	GetEgressAllowlistShrink() *string
	SetPluginId(v string) *CreateContextDatabaseSyncConnectionShrinkRequest
	GetPluginId() *string
	SetSourceDomain(v string) *CreateContextDatabaseSyncConnectionShrinkRequest
	GetSourceDomain() *string
	SetWorkspaceId(v string) *CreateContextDatabaseSyncConnectionShrinkRequest
	GetWorkspaceId() *string
}

type CreateContextDatabaseSyncConnectionShrinkRequest struct {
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
	EgressAllowlistShrink *string `json:"EgressAllowlist,omitempty" xml:"EgressAllowlist,omitempty"`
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

func (s CreateContextDatabaseSyncConnectionShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateContextDatabaseSyncConnectionShrinkRequest) GoString() string {
	return s.String()
}

func (s *CreateContextDatabaseSyncConnectionShrinkRequest) GetAuthKind() *string {
	return s.AuthKind
}

func (s *CreateContextDatabaseSyncConnectionShrinkRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *CreateContextDatabaseSyncConnectionShrinkRequest) GetDisplayName() *string {
	return s.DisplayName
}

func (s *CreateContextDatabaseSyncConnectionShrinkRequest) GetEgressAllowlistShrink() *string {
	return s.EgressAllowlistShrink
}

func (s *CreateContextDatabaseSyncConnectionShrinkRequest) GetPluginId() *string {
	return s.PluginId
}

func (s *CreateContextDatabaseSyncConnectionShrinkRequest) GetSourceDomain() *string {
	return s.SourceDomain
}

func (s *CreateContextDatabaseSyncConnectionShrinkRequest) GetWorkspaceId() *string {
	return s.WorkspaceId
}

func (s *CreateContextDatabaseSyncConnectionShrinkRequest) SetAuthKind(v string) *CreateContextDatabaseSyncConnectionShrinkRequest {
	s.AuthKind = &v
	return s
}

func (s *CreateContextDatabaseSyncConnectionShrinkRequest) SetClientToken(v string) *CreateContextDatabaseSyncConnectionShrinkRequest {
	s.ClientToken = &v
	return s
}

func (s *CreateContextDatabaseSyncConnectionShrinkRequest) SetDisplayName(v string) *CreateContextDatabaseSyncConnectionShrinkRequest {
	s.DisplayName = &v
	return s
}

func (s *CreateContextDatabaseSyncConnectionShrinkRequest) SetEgressAllowlistShrink(v string) *CreateContextDatabaseSyncConnectionShrinkRequest {
	s.EgressAllowlistShrink = &v
	return s
}

func (s *CreateContextDatabaseSyncConnectionShrinkRequest) SetPluginId(v string) *CreateContextDatabaseSyncConnectionShrinkRequest {
	s.PluginId = &v
	return s
}

func (s *CreateContextDatabaseSyncConnectionShrinkRequest) SetSourceDomain(v string) *CreateContextDatabaseSyncConnectionShrinkRequest {
	s.SourceDomain = &v
	return s
}

func (s *CreateContextDatabaseSyncConnectionShrinkRequest) SetWorkspaceId(v string) *CreateContextDatabaseSyncConnectionShrinkRequest {
	s.WorkspaceId = &v
	return s
}

func (s *CreateContextDatabaseSyncConnectionShrinkRequest) Validate() error {
	return dara.Validate(s)
}
