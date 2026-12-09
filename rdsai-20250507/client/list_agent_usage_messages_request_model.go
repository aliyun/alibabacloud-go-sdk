// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListAgentUsageMessagesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetConversationId(v string) *ListAgentUsageMessagesRequest
	GetConversationId() *string
	SetCursor(v string) *ListAgentUsageMessagesRequest
	GetCursor() *string
	SetLimit(v int32) *ListAgentUsageMessagesRequest
	GetLimit() *int32
	SetModelIds(v string) *ListAgentUsageMessagesRequest
	GetModelIds() *string
	SetMonth(v string) *ListAgentUsageMessagesRequest
	GetMonth() *string
}

type ListAgentUsageMessagesRequest struct {
	// The conversation UUID.
	//
	// This parameter is required.
	//
	// example:
	//
	// 14bd2b24-0cb1-4b13-8c58-ec472830824f
	ConversationId *string `json:"ConversationId,omitempty" xml:"ConversationId,omitempty"`
	// The NextCursor returned by the previous query.
	//
	// example:
	//
	// 2026-12-02T08:15:42|7f4a9b2c-63de-4e81-9a27-5cb8d103e6f2
	Cursor *string `json:"Cursor,omitempty" xml:"Cursor,omitempty"`
	// The number of items per page. Valid values: 1 to 100. Default value: 50.
	//
	// example:
	//
	// 50
	Limit *int32 `json:"Limit,omitempty" xml:"Limit,omitempty"`
	// The model IDs, separated by commas. If a match is found, the total consumption of the conversation or message is displayed.
	//
	// example:
	//
	// deepseek-v4.1-flash
	ModelIds *string `json:"ModelIds,omitempty" xml:"ModelIds,omitempty"`
	// The calendar month in YYYY-MM format. If omitted, all settled usage for the conversation is queried.
	//
	// example:
	//
	// 2026-12
	Month *string `json:"Month,omitempty" xml:"Month,omitempty"`
}

func (s ListAgentUsageMessagesRequest) String() string {
	return dara.Prettify(s)
}

func (s ListAgentUsageMessagesRequest) GoString() string {
	return s.String()
}

func (s *ListAgentUsageMessagesRequest) GetConversationId() *string {
	return s.ConversationId
}

func (s *ListAgentUsageMessagesRequest) GetCursor() *string {
	return s.Cursor
}

func (s *ListAgentUsageMessagesRequest) GetLimit() *int32 {
	return s.Limit
}

func (s *ListAgentUsageMessagesRequest) GetModelIds() *string {
	return s.ModelIds
}

func (s *ListAgentUsageMessagesRequest) GetMonth() *string {
	return s.Month
}

func (s *ListAgentUsageMessagesRequest) SetConversationId(v string) *ListAgentUsageMessagesRequest {
	s.ConversationId = &v
	return s
}

func (s *ListAgentUsageMessagesRequest) SetCursor(v string) *ListAgentUsageMessagesRequest {
	s.Cursor = &v
	return s
}

func (s *ListAgentUsageMessagesRequest) SetLimit(v int32) *ListAgentUsageMessagesRequest {
	s.Limit = &v
	return s
}

func (s *ListAgentUsageMessagesRequest) SetModelIds(v string) *ListAgentUsageMessagesRequest {
	s.ModelIds = &v
	return s
}

func (s *ListAgentUsageMessagesRequest) SetMonth(v string) *ListAgentUsageMessagesRequest {
	s.Month = &v
	return s
}

func (s *ListAgentUsageMessagesRequest) Validate() error {
	return dara.Validate(s)
}
