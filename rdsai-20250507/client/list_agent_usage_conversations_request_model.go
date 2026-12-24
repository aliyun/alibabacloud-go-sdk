// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListAgentUsageConversationsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetChannelIds(v string) *ListAgentUsageConversationsRequest
	GetChannelIds() *string
	SetCursor(v string) *ListAgentUsageConversationsRequest
	GetCursor() *string
	SetLimit(v int32) *ListAgentUsageConversationsRequest
	GetLimit() *int32
	SetModelIds(v string) *ListAgentUsageConversationsRequest
	GetModelIds() *string
	SetMonth(v string) *ListAgentUsageConversationsRequest
	GetMonth() *string
	SetPageNumber(v int32) *ListAgentUsageConversationsRequest
	GetPageNumber() *int32
	SetSources(v string) *ListAgentUsageConversationsRequest
	GetSources() *string
	SetUsageTypes(v string) *ListAgentUsageConversationsRequest
	GetUsageTypes() *string
}

type ListAgentUsageConversationsRequest struct {
	// The UUIDs of the IM channels. Separate multiple UUIDs with commas (,). This parameter takes effect only when the IM source is selected.
	//
	// example:
	//
	// c72ca8e4-70f7-4a2a-9a09-c3c35c4738ec
	ChannelIds *string `json:"ChannelIds,omitempty" xml:"ChannelIds,omitempty"`
	// The NextCursor returned by the previous query.
	//
	// example:
	//
	// 2026-12-02T08:15:42|14bd2b24-0cb1-4b13-8c58-ec472830824f
	Cursor *string `json:"Cursor,omitempty" xml:"Cursor,omitempty"`
	// The number of entries per page. Valid values: 1 to 100. Default value: 50.
	//
	// example:
	//
	// 50
	Limit *int32 `json:"Limit,omitempty" xml:"Limit,omitempty"`
	// The model IDs. Separate multiple IDs with commas (,). If a match is found, the total consumption of the session or message is displayed.
	//
	// example:
	//
	// qwen4-max
	ModelIds *string `json:"ModelIds,omitempty" xml:"ModelIds,omitempty"`
	// The calendar month in the YYYY-MM format. If omitted, the current month is queried.
	//
	// example:
	//
	// 2026-12
	Month *string `json:"Month,omitempty" xml:"Month,omitempty"`
	// The page number. Pages start from 1. Maximum value: 2147483647. If you specify this parameter, the corresponding page is directly queried. This parameter cannot be used together with a non-empty Cursor. If this parameter is omitted, cursor-based pagination is used.
	//
	// example:
	//
	// 2
	PageNumber *int32 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The sources. Valid values: chat, im, scheduled_task, and ai_post. Separate multiple values with commas (,).
	//
	// example:
	//
	// chat,im
	Sources *string `json:"Sources,omitempty" xml:"Sources,omitempty"`
	// Filters the usage types aggregated by session or task. Valid values: free, postpay, included, and mixed. Separate multiple values with commas. Only the specified types are matched. The total count is calculated and the results are paginated after filtering.
	//
	// example:
	//
	// postpay
	UsageTypes *string `json:"UsageTypes,omitempty" xml:"UsageTypes,omitempty"`
}

func (s ListAgentUsageConversationsRequest) String() string {
	return dara.Prettify(s)
}

func (s ListAgentUsageConversationsRequest) GoString() string {
	return s.String()
}

func (s *ListAgentUsageConversationsRequest) GetChannelIds() *string {
	return s.ChannelIds
}

func (s *ListAgentUsageConversationsRequest) GetCursor() *string {
	return s.Cursor
}

func (s *ListAgentUsageConversationsRequest) GetLimit() *int32 {
	return s.Limit
}

func (s *ListAgentUsageConversationsRequest) GetModelIds() *string {
	return s.ModelIds
}

func (s *ListAgentUsageConversationsRequest) GetMonth() *string {
	return s.Month
}

func (s *ListAgentUsageConversationsRequest) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *ListAgentUsageConversationsRequest) GetSources() *string {
	return s.Sources
}

func (s *ListAgentUsageConversationsRequest) GetUsageTypes() *string {
	return s.UsageTypes
}

func (s *ListAgentUsageConversationsRequest) SetChannelIds(v string) *ListAgentUsageConversationsRequest {
	s.ChannelIds = &v
	return s
}

func (s *ListAgentUsageConversationsRequest) SetCursor(v string) *ListAgentUsageConversationsRequest {
	s.Cursor = &v
	return s
}

func (s *ListAgentUsageConversationsRequest) SetLimit(v int32) *ListAgentUsageConversationsRequest {
	s.Limit = &v
	return s
}

func (s *ListAgentUsageConversationsRequest) SetModelIds(v string) *ListAgentUsageConversationsRequest {
	s.ModelIds = &v
	return s
}

func (s *ListAgentUsageConversationsRequest) SetMonth(v string) *ListAgentUsageConversationsRequest {
	s.Month = &v
	return s
}

func (s *ListAgentUsageConversationsRequest) SetPageNumber(v int32) *ListAgentUsageConversationsRequest {
	s.PageNumber = &v
	return s
}

func (s *ListAgentUsageConversationsRequest) SetSources(v string) *ListAgentUsageConversationsRequest {
	s.Sources = &v
	return s
}

func (s *ListAgentUsageConversationsRequest) SetUsageTypes(v string) *ListAgentUsageConversationsRequest {
	s.UsageTypes = &v
	return s
}

func (s *ListAgentUsageConversationsRequest) Validate() error {
	return dara.Validate(s)
}
