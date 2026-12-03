// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListConversationsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAgentType(v string) *ListConversationsRequest
	GetAgentType() *string
	SetConversationId(v string) *ListConversationsRequest
	GetConversationId() *string
	SetKeyword(v string) *ListConversationsRequest
	GetKeyword() *string
	SetMaxResults(v int32) *ListConversationsRequest
	GetMaxResults() *int32
	SetNextToken(v string) *ListConversationsRequest
	GetNextToken() *string
	SetStatus(v string) *ListConversationsRequest
	GetStatus() *string
}

type ListConversationsRequest struct {
	// The agent type used to filter results. Valid values: MaxAgent (MaxCompute intelligent assistant, default value) and DataAgent (data analytics agent).
	//
	// example:
	//
	// DataAgent
	AgentType *string `json:"agentType,omitempty" xml:"agentType,omitempty"`
	// The session ID used for exact match filtering. The maximum length is 128 characters.
	//
	// example:
	//
	// 123456789012****#cn-shanghai#1ee04bea-0488-46b6-b85b-827e3cd37e55
	ConversationId *string `json:"conversationId,omitempty" xml:"conversationId,omitempty"`
	// The keyword used to filter results by matching session titles. The maximum length is 100 characters.
	//
	// example:
	//
	// Sales analysis
	Keyword *string `json:"keyword,omitempty" xml:"keyword,omitempty"`
	// The maximum number of sessions to return in the current request. Valid values: 1 to 100. Default value: 20.
	//
	// example:
	//
	// 20
	MaxResults *int32 `json:"maxResults,omitempty" xml:"maxResults,omitempty"`
	// The pagination token. Leave this parameter empty for the first query. For subsequent queries, pass the nextToken value returned in the previous response. An empty nextToken value in the response indicates that no more data is available.
	//
	// example:
	//
	// eyJvZmZzZXQiOjIwfQ==
	NextToken *string `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
	// The session status used to filter results. Valid values: active (active sessions, default value) and archived (archived sessions).
	//
	// example:
	//
	// active
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
}

func (s ListConversationsRequest) String() string {
	return dara.Prettify(s)
}

func (s ListConversationsRequest) GoString() string {
	return s.String()
}

func (s *ListConversationsRequest) GetAgentType() *string {
	return s.AgentType
}

func (s *ListConversationsRequest) GetConversationId() *string {
	return s.ConversationId
}

func (s *ListConversationsRequest) GetKeyword() *string {
	return s.Keyword
}

func (s *ListConversationsRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListConversationsRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *ListConversationsRequest) GetStatus() *string {
	return s.Status
}

func (s *ListConversationsRequest) SetAgentType(v string) *ListConversationsRequest {
	s.AgentType = &v
	return s
}

func (s *ListConversationsRequest) SetConversationId(v string) *ListConversationsRequest {
	s.ConversationId = &v
	return s
}

func (s *ListConversationsRequest) SetKeyword(v string) *ListConversationsRequest {
	s.Keyword = &v
	return s
}

func (s *ListConversationsRequest) SetMaxResults(v int32) *ListConversationsRequest {
	s.MaxResults = &v
	return s
}

func (s *ListConversationsRequest) SetNextToken(v string) *ListConversationsRequest {
	s.NextToken = &v
	return s
}

func (s *ListConversationsRequest) SetStatus(v string) *ListConversationsRequest {
	s.Status = &v
	return s
}

func (s *ListConversationsRequest) Validate() error {
	return dara.Validate(s)
}
