// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iStartContextDatabaseSyncSourceDiscoveryRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClientToken(v string) *StartContextDatabaseSyncSourceDiscoveryRequest
	GetClientToken() *string
	SetDiscoveryScope(v string) *StartContextDatabaseSyncSourceDiscoveryRequest
	GetDiscoveryScope() *string
	SetParentKey(v string) *StartContextDatabaseSyncSourceDiscoveryRequest
	GetParentKey() *string
	SetSourceId(v string) *StartContextDatabaseSyncSourceDiscoveryRequest
	GetSourceId() *string
	SetWorkspaceId(v string) *StartContextDatabaseSyncSourceDiscoveryRequest
	GetWorkspaceId() *string
}

type StartContextDatabaseSyncSourceDiscoveryRequest struct {
	// The idempotency token.
	//
	// example:
	//
	// sync-connection-20260923-001
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// The discovery scope. A value of full discovers the entire data source, and the expansion depth is determined by the datasource config. A value of children discovers only the direct child nodes of the node specified by ParentKey, with a fixed depth of 1. Default value: full.
	//
	// example:
	//
	// children
	DiscoveryScope *string `json:"DiscoveryScope,omitempty" xml:"DiscoveryScope,omitempty"`
	// The parent node identifier. This parameter is valid only when DiscoveryScope is set to children. The value is the NodeKey of the target node, and the format varies depending on the plug-in. For example, the format for Lark is feishu:folder:<token>. If this parameter is omitted or an empty string is passed, the root level is used. If this parameter is passed when DiscoveryScope is set to full, a 400 error (InvalidParameter) is returned.
	//
	// example:
	//
	// feishu:folder:abc
	ParentKey *string `json:"ParentKey,omitempty" xml:"ParentKey,omitempty"`
	// The data source ID, which is a system-generated UUID.
	//
	// This parameter is required.
	//
	// example:
	//
	// 550e8400-e29b-41d4-a716-446655440000
	SourceId *string `json:"SourceId,omitempty" xml:"SourceId,omitempty"`
	// The workspace ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// ws-as1llqmkol****
	WorkspaceId *string `json:"WorkspaceId,omitempty" xml:"WorkspaceId,omitempty"`
}

func (s StartContextDatabaseSyncSourceDiscoveryRequest) String() string {
	return dara.Prettify(s)
}

func (s StartContextDatabaseSyncSourceDiscoveryRequest) GoString() string {
	return s.String()
}

func (s *StartContextDatabaseSyncSourceDiscoveryRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *StartContextDatabaseSyncSourceDiscoveryRequest) GetDiscoveryScope() *string {
	return s.DiscoveryScope
}

func (s *StartContextDatabaseSyncSourceDiscoveryRequest) GetParentKey() *string {
	return s.ParentKey
}

func (s *StartContextDatabaseSyncSourceDiscoveryRequest) GetSourceId() *string {
	return s.SourceId
}

func (s *StartContextDatabaseSyncSourceDiscoveryRequest) GetWorkspaceId() *string {
	return s.WorkspaceId
}

func (s *StartContextDatabaseSyncSourceDiscoveryRequest) SetClientToken(v string) *StartContextDatabaseSyncSourceDiscoveryRequest {
	s.ClientToken = &v
	return s
}

func (s *StartContextDatabaseSyncSourceDiscoveryRequest) SetDiscoveryScope(v string) *StartContextDatabaseSyncSourceDiscoveryRequest {
	s.DiscoveryScope = &v
	return s
}

func (s *StartContextDatabaseSyncSourceDiscoveryRequest) SetParentKey(v string) *StartContextDatabaseSyncSourceDiscoveryRequest {
	s.ParentKey = &v
	return s
}

func (s *StartContextDatabaseSyncSourceDiscoveryRequest) SetSourceId(v string) *StartContextDatabaseSyncSourceDiscoveryRequest {
	s.SourceId = &v
	return s
}

func (s *StartContextDatabaseSyncSourceDiscoveryRequest) SetWorkspaceId(v string) *StartContextDatabaseSyncSourceDiscoveryRequest {
	s.WorkspaceId = &v
	return s
}

func (s *StartContextDatabaseSyncSourceDiscoveryRequest) Validate() error {
	return dara.Validate(s)
}
