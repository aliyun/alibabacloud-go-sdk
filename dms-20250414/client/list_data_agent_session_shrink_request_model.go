// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListDataAgentSessionShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCreateEndTime(v int64) *ListDataAgentSessionShrinkRequest
	GetCreateEndTime() *int64
	SetCreateStartTime(v int64) *ListDataAgentSessionShrinkRequest
	GetCreateStartTime() *int64
	SetCreatorId(v string) *ListDataAgentSessionShrinkRequest
	GetCreatorId() *string
	SetCustomAgentId(v string) *ListDataAgentSessionShrinkRequest
	GetCustomAgentId() *string
	SetDMSUnit(v string) *ListDataAgentSessionShrinkRequest
	GetDMSUnit() *string
	SetExcludeSessionEntriesShrink(v string) *ListDataAgentSessionShrinkRequest
	GetExcludeSessionEntriesShrink() *string
	SetIsSaved(v bool) *ListDataAgentSessionShrinkRequest
	GetIsSaved() *bool
	SetMode(v string) *ListDataAgentSessionShrinkRequest
	GetMode() *string
	SetPageNumber(v int32) *ListDataAgentSessionShrinkRequest
	GetPageNumber() *int32
	SetPageSize(v int32) *ListDataAgentSessionShrinkRequest
	GetPageSize() *int32
	SetQueryType(v string) *ListDataAgentSessionShrinkRequest
	GetQueryType() *string
	SetTitle(v string) *ListDataAgentSessionShrinkRequest
	GetTitle() *string
	SetWorkspaceId(v string) *ListDataAgentSessionShrinkRequest
	GetWorkspaceId() *string
}

type ListDataAgentSessionShrinkRequest struct {
	// The end time for session creation.
	//
	// example:
	//
	// 1770912000000
	CreateEndTime *int64 `json:"CreateEndTime,omitempty" xml:"CreateEndTime,omitempty"`
	// The start time for session creation.
	//
	// example:
	//
	// 1770825600000
	CreateStartTime *int64 `json:"CreateStartTime,omitempty" xml:"CreateStartTime,omitempty"`
	// The ID of the session creator.
	//
	// example:
	//
	// 2096******
	CreatorId *string `json:"CreatorId,omitempty" xml:"CreatorId,omitempty"`
	// The custom agent ID.
	//
	// example:
	//
	// ca-4y3ca4khkcu**********ysf
	CustomAgentId *string `json:"CustomAgentId,omitempty" xml:"CustomAgentId,omitempty"`
	// The current DMS unit.
	//
	// example:
	//
	// cn-hangzhou
	DMSUnit *string `json:"DMSUnit,omitempty" xml:"DMSUnit,omitempty"`
	// The session types to exclude.
	//
	// example:
	//
	// ["SDK"]
	ExcludeSessionEntriesShrink *string `json:"ExcludeSessionEntries,omitempty" xml:"ExcludeSessionEntries,omitempty"`
	// Specifies whether to retrieve only favorited sessions.
	//
	// example:
	//
	// true
	IsSaved *bool `json:"IsSaved,omitempty" xml:"IsSaved,omitempty"`
	// The mode. Valid values: Analysis, Coding.
	//
	// example:
	//
	// Analysis
	Mode *string `json:"Mode,omitempty" xml:"Mode,omitempty"`
	// The page number.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The number of entries per page.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The session type. This parameter is required when a workspace is specified.
	//
	// example:
	//
	// myFavorite
	QueryType *string `json:"QueryType,omitempty" xml:"QueryType,omitempty"`
	// The Data Agent title. Fuzzy match is supported.
	//
	// example:
	//
	// Help me analyze this data
	Title *string `json:"Title,omitempty" xml:"Title,omitempty"`
	// The workspace ID.
	//
	// example:
	//
	// 20923*****7291
	WorkspaceId *string `json:"WorkspaceId,omitempty" xml:"WorkspaceId,omitempty"`
}

func (s ListDataAgentSessionShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s ListDataAgentSessionShrinkRequest) GoString() string {
	return s.String()
}

func (s *ListDataAgentSessionShrinkRequest) GetCreateEndTime() *int64 {
	return s.CreateEndTime
}

func (s *ListDataAgentSessionShrinkRequest) GetCreateStartTime() *int64 {
	return s.CreateStartTime
}

func (s *ListDataAgentSessionShrinkRequest) GetCreatorId() *string {
	return s.CreatorId
}

func (s *ListDataAgentSessionShrinkRequest) GetCustomAgentId() *string {
	return s.CustomAgentId
}

func (s *ListDataAgentSessionShrinkRequest) GetDMSUnit() *string {
	return s.DMSUnit
}

func (s *ListDataAgentSessionShrinkRequest) GetExcludeSessionEntriesShrink() *string {
	return s.ExcludeSessionEntriesShrink
}

func (s *ListDataAgentSessionShrinkRequest) GetIsSaved() *bool {
	return s.IsSaved
}

func (s *ListDataAgentSessionShrinkRequest) GetMode() *string {
	return s.Mode
}

func (s *ListDataAgentSessionShrinkRequest) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *ListDataAgentSessionShrinkRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListDataAgentSessionShrinkRequest) GetQueryType() *string {
	return s.QueryType
}

func (s *ListDataAgentSessionShrinkRequest) GetTitle() *string {
	return s.Title
}

func (s *ListDataAgentSessionShrinkRequest) GetWorkspaceId() *string {
	return s.WorkspaceId
}

func (s *ListDataAgentSessionShrinkRequest) SetCreateEndTime(v int64) *ListDataAgentSessionShrinkRequest {
	s.CreateEndTime = &v
	return s
}

func (s *ListDataAgentSessionShrinkRequest) SetCreateStartTime(v int64) *ListDataAgentSessionShrinkRequest {
	s.CreateStartTime = &v
	return s
}

func (s *ListDataAgentSessionShrinkRequest) SetCreatorId(v string) *ListDataAgentSessionShrinkRequest {
	s.CreatorId = &v
	return s
}

func (s *ListDataAgentSessionShrinkRequest) SetCustomAgentId(v string) *ListDataAgentSessionShrinkRequest {
	s.CustomAgentId = &v
	return s
}

func (s *ListDataAgentSessionShrinkRequest) SetDMSUnit(v string) *ListDataAgentSessionShrinkRequest {
	s.DMSUnit = &v
	return s
}

func (s *ListDataAgentSessionShrinkRequest) SetExcludeSessionEntriesShrink(v string) *ListDataAgentSessionShrinkRequest {
	s.ExcludeSessionEntriesShrink = &v
	return s
}

func (s *ListDataAgentSessionShrinkRequest) SetIsSaved(v bool) *ListDataAgentSessionShrinkRequest {
	s.IsSaved = &v
	return s
}

func (s *ListDataAgentSessionShrinkRequest) SetMode(v string) *ListDataAgentSessionShrinkRequest {
	s.Mode = &v
	return s
}

func (s *ListDataAgentSessionShrinkRequest) SetPageNumber(v int32) *ListDataAgentSessionShrinkRequest {
	s.PageNumber = &v
	return s
}

func (s *ListDataAgentSessionShrinkRequest) SetPageSize(v int32) *ListDataAgentSessionShrinkRequest {
	s.PageSize = &v
	return s
}

func (s *ListDataAgentSessionShrinkRequest) SetQueryType(v string) *ListDataAgentSessionShrinkRequest {
	s.QueryType = &v
	return s
}

func (s *ListDataAgentSessionShrinkRequest) SetTitle(v string) *ListDataAgentSessionShrinkRequest {
	s.Title = &v
	return s
}

func (s *ListDataAgentSessionShrinkRequest) SetWorkspaceId(v string) *ListDataAgentSessionShrinkRequest {
	s.WorkspaceId = &v
	return s
}

func (s *ListDataAgentSessionShrinkRequest) Validate() error {
	return dara.Validate(s)
}
