// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetConversationMessagesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetMaxResults(v int32) *GetConversationMessagesRequest
	GetMaxResults() *int32
	SetNextToken(v string) *GetConversationMessagesRequest
	GetNextToken() *string
	SetRefreshRuns(v bool) *GetConversationMessagesRequest
	GetRefreshRuns() *bool
}

type GetConversationMessagesRequest struct {
	// The maximum number of messages to return in this request. Valid values: 1 to 200. Default value: 50.
	//
	// example:
	//
	// 50
	MaxResults *int32 `json:"maxResults,omitempty" xml:"maxResults,omitempty"`
	// The pagination token. Leave this parameter empty for the first query. For subsequent queries, pass the nextToken value returned in the previous response. An empty nextToken value in the response indicates that no more data is available.
	//
	// example:
	//
	// eyJvZmZzZXQiOjUwfQ==
	NextToken *string `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
	// Specifies whether to refresh the latest status of analysis runs in the conversation before reading the history. Valid values:
	//
	// - true: Refreshes the status.
	//
	// - false: Does not refresh the status.
	//
	// Default value: false. The refresh results are returned in the runRefresh field.
	RefreshRuns *bool `json:"refreshRuns,omitempty" xml:"refreshRuns,omitempty"`
}

func (s GetConversationMessagesRequest) String() string {
	return dara.Prettify(s)
}

func (s GetConversationMessagesRequest) GoString() string {
	return s.String()
}

func (s *GetConversationMessagesRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *GetConversationMessagesRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *GetConversationMessagesRequest) GetRefreshRuns() *bool {
	return s.RefreshRuns
}

func (s *GetConversationMessagesRequest) SetMaxResults(v int32) *GetConversationMessagesRequest {
	s.MaxResults = &v
	return s
}

func (s *GetConversationMessagesRequest) SetNextToken(v string) *GetConversationMessagesRequest {
	s.NextToken = &v
	return s
}

func (s *GetConversationMessagesRequest) SetRefreshRuns(v bool) *GetConversationMessagesRequest {
	s.RefreshRuns = &v
	return s
}

func (s *GetConversationMessagesRequest) Validate() error {
	return dara.Validate(s)
}
