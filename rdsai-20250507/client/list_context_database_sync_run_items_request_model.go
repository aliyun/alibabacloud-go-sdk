// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListContextDatabaseSyncRunItemsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetPage(v int32) *ListContextDatabaseSyncRunItemsRequest
	GetPage() *int32
	SetPageSize(v int32) *ListContextDatabaseSyncRunItemsRequest
	GetPageSize() *int32
	SetRunId(v string) *ListContextDatabaseSyncRunItemsRequest
	GetRunId() *string
	SetWorkspaceId(v string) *ListContextDatabaseSyncRunItemsRequest
	GetWorkspaceId() *string
}

type ListContextDatabaseSyncRunItemsRequest struct {
	// The page number, starting from 1.
	//
	// example:
	//
	// 1
	Page *int32 `json:"Page,omitempty" xml:"Page,omitempty"`
	// The number of entries per page.
	//
	// example:
	//
	// 20
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The run ID, which is a system-generated UUID.
	//
	// This parameter is required.
	//
	// example:
	//
	// 550e8400-e29b-41d4-a716-446655440000
	RunId *string `json:"RunId,omitempty" xml:"RunId,omitempty"`
	// The workspace ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// ws-as1llqmkol****
	WorkspaceId *string `json:"WorkspaceId,omitempty" xml:"WorkspaceId,omitempty"`
}

func (s ListContextDatabaseSyncRunItemsRequest) String() string {
	return dara.Prettify(s)
}

func (s ListContextDatabaseSyncRunItemsRequest) GoString() string {
	return s.String()
}

func (s *ListContextDatabaseSyncRunItemsRequest) GetPage() *int32 {
	return s.Page
}

func (s *ListContextDatabaseSyncRunItemsRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListContextDatabaseSyncRunItemsRequest) GetRunId() *string {
	return s.RunId
}

func (s *ListContextDatabaseSyncRunItemsRequest) GetWorkspaceId() *string {
	return s.WorkspaceId
}

func (s *ListContextDatabaseSyncRunItemsRequest) SetPage(v int32) *ListContextDatabaseSyncRunItemsRequest {
	s.Page = &v
	return s
}

func (s *ListContextDatabaseSyncRunItemsRequest) SetPageSize(v int32) *ListContextDatabaseSyncRunItemsRequest {
	s.PageSize = &v
	return s
}

func (s *ListContextDatabaseSyncRunItemsRequest) SetRunId(v string) *ListContextDatabaseSyncRunItemsRequest {
	s.RunId = &v
	return s
}

func (s *ListContextDatabaseSyncRunItemsRequest) SetWorkspaceId(v string) *ListContextDatabaseSyncRunItemsRequest {
	s.WorkspaceId = &v
	return s
}

func (s *ListContextDatabaseSyncRunItemsRequest) Validate() error {
	return dara.Validate(s)
}
