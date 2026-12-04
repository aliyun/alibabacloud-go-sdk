// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetConversationsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetFlowId(v string) *GetConversationsRequest
	GetFlowId() *string
	SetLastId(v string) *GetConversationsRequest
	GetLastId() *string
	SetLimit(v string) *GetConversationsRequest
	GetLimit() *string
	SetPinned(v string) *GetConversationsRequest
	GetPinned() *string
	SetScheduleId(v string) *GetConversationsRequest
	GetScheduleId() *string
	SetSortBy(v string) *GetConversationsRequest
	GetSortBy() *string
	SetWorkspaceId(v string) *GetConversationsRequest
	GetWorkspaceId() *string
}

type GetConversationsRequest struct {
	// The ID of the flow.
	//
	// example:
	//
	// flow-c5007b4a03a2446cbe9d
	FlowId *string `json:"FlowId,omitempty" xml:"FlowId,omitempty"`
	// The ID of the last conversation record.
	//
	// example:
	//
	// 77be60cd-237b-4ca9-9c46-48b663cb****
	LastId *string `json:"LastId,omitempty" xml:"LastId,omitempty"`
	// The Settings for the number of entries per page during paging in a paged query. Valid values: 1 to 100.
	//
	// example:
	//
	// 10
	Limit *string `json:"Limit,omitempty" xml:"Limit,omitempty"`
	// The pinning mark for favorite applications.
	//
	// example:
	//
	// true
	Pinned *string `json:"Pinned,omitempty" xml:"Pinned,omitempty"`
	// The UUID of the scheduled task.
	//
	// example:
	//
	// 68c91a09-59e0-4050-b477-5188653c82d4
	ScheduleId *string `json:"ScheduleId,omitempty" xml:"ScheduleId,omitempty"`
	// The sorting criterion.
	//
	// example:
	//
	// CreatedAt
	SortBy *string `json:"SortBy,omitempty" xml:"SortBy,omitempty"`
	// The ID of the ContextDB workspace.
	//
	// example:
	//
	// 00000000-0000-4000-8000-000000000001
	WorkspaceId *string `json:"WorkspaceId,omitempty" xml:"WorkspaceId,omitempty"`
}

func (s GetConversationsRequest) String() string {
	return dara.Prettify(s)
}

func (s GetConversationsRequest) GoString() string {
	return s.String()
}

func (s *GetConversationsRequest) GetFlowId() *string {
	return s.FlowId
}

func (s *GetConversationsRequest) GetLastId() *string {
	return s.LastId
}

func (s *GetConversationsRequest) GetLimit() *string {
	return s.Limit
}

func (s *GetConversationsRequest) GetPinned() *string {
	return s.Pinned
}

func (s *GetConversationsRequest) GetScheduleId() *string {
	return s.ScheduleId
}

func (s *GetConversationsRequest) GetSortBy() *string {
	return s.SortBy
}

func (s *GetConversationsRequest) GetWorkspaceId() *string {
	return s.WorkspaceId
}

func (s *GetConversationsRequest) SetFlowId(v string) *GetConversationsRequest {
	s.FlowId = &v
	return s
}

func (s *GetConversationsRequest) SetLastId(v string) *GetConversationsRequest {
	s.LastId = &v
	return s
}

func (s *GetConversationsRequest) SetLimit(v string) *GetConversationsRequest {
	s.Limit = &v
	return s
}

func (s *GetConversationsRequest) SetPinned(v string) *GetConversationsRequest {
	s.Pinned = &v
	return s
}

func (s *GetConversationsRequest) SetScheduleId(v string) *GetConversationsRequest {
	s.ScheduleId = &v
	return s
}

func (s *GetConversationsRequest) SetSortBy(v string) *GetConversationsRequest {
	s.SortBy = &v
	return s
}

func (s *GetConversationsRequest) SetWorkspaceId(v string) *GetConversationsRequest {
	s.WorkspaceId = &v
	return s
}

func (s *GetConversationsRequest) Validate() error {
	return dara.Validate(s)
}
