// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListContextDatabaseSyncSourceTreeNodesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDiscoveryScope(v string) *ListContextDatabaseSyncSourceTreeNodesRequest
	GetDiscoveryScope() *string
	SetPageSize(v int32) *ListContextDatabaseSyncSourceTreeNodesRequest
	GetPageSize() *int32
	SetParentKey(v string) *ListContextDatabaseSyncSourceTreeNodesRequest
	GetParentKey() *string
	SetSourceId(v string) *ListContextDatabaseSyncSourceTreeNodesRequest
	GetSourceId() *string
	SetWorkspaceId(v string) *ListContextDatabaseSyncSourceTreeNodesRequest
	GetWorkspaceId() *string
}

type ListContextDatabaseSyncSourceTreeNodesRequest struct {
	// The read scope. If set to full, a flat array of all discovered nodes in the entire data source is returned without pagination. If set to children, only the direct child nodes of the node specified by ParentKey are returned, and the number of returned nodes is limited by PageSize. Default value: full.
	//
	// example:
	//
	// children
	DiscoveryScope *string `json:"DiscoveryScope,omitempty" xml:"DiscoveryScope,omitempty"`
	// The maximum number of nodes to return. This parameter takes effect only when DiscoveryScope is set to children. Default value: 200. Minimum value: 1. Maximum value: 1000. If a value greater than 1000 is passed, it is truncated to 1000. This operation does not support cursors, and you cannot paginate to read the excess nodes.
	//
	// example:
	//
	// 200
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The parent node identifier. This parameter takes effect only when DiscoveryScope is set to children. The value is the NodeKey of the target node, and the format varies based on the plugin. For example, the format for Lark is feishu:folder:<token>. If this parameter is omitted or an empty string is passed, the root level is queried. This parameter is ignored when DiscoveryScope is set to full.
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

func (s ListContextDatabaseSyncSourceTreeNodesRequest) String() string {
	return dara.Prettify(s)
}

func (s ListContextDatabaseSyncSourceTreeNodesRequest) GoString() string {
	return s.String()
}

func (s *ListContextDatabaseSyncSourceTreeNodesRequest) GetDiscoveryScope() *string {
	return s.DiscoveryScope
}

func (s *ListContextDatabaseSyncSourceTreeNodesRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListContextDatabaseSyncSourceTreeNodesRequest) GetParentKey() *string {
	return s.ParentKey
}

func (s *ListContextDatabaseSyncSourceTreeNodesRequest) GetSourceId() *string {
	return s.SourceId
}

func (s *ListContextDatabaseSyncSourceTreeNodesRequest) GetWorkspaceId() *string {
	return s.WorkspaceId
}

func (s *ListContextDatabaseSyncSourceTreeNodesRequest) SetDiscoveryScope(v string) *ListContextDatabaseSyncSourceTreeNodesRequest {
	s.DiscoveryScope = &v
	return s
}

func (s *ListContextDatabaseSyncSourceTreeNodesRequest) SetPageSize(v int32) *ListContextDatabaseSyncSourceTreeNodesRequest {
	s.PageSize = &v
	return s
}

func (s *ListContextDatabaseSyncSourceTreeNodesRequest) SetParentKey(v string) *ListContextDatabaseSyncSourceTreeNodesRequest {
	s.ParentKey = &v
	return s
}

func (s *ListContextDatabaseSyncSourceTreeNodesRequest) SetSourceId(v string) *ListContextDatabaseSyncSourceTreeNodesRequest {
	s.SourceId = &v
	return s
}

func (s *ListContextDatabaseSyncSourceTreeNodesRequest) SetWorkspaceId(v string) *ListContextDatabaseSyncSourceTreeNodesRequest {
	s.WorkspaceId = &v
	return s
}

func (s *ListContextDatabaseSyncSourceTreeNodesRequest) Validate() error {
	return dara.Validate(s)
}
