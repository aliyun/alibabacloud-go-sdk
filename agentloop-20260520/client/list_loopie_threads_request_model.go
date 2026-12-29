// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListLoopieThreadsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAgentspace(v string) *ListLoopieThreadsRequest
	GetAgentspace() *string
	SetIncludeMission(v bool) *ListLoopieThreadsRequest
	GetIncludeMission() *bool
	SetMaxResults(v int32) *ListLoopieThreadsRequest
	GetMaxResults() *int32
	SetNextToken(v string) *ListLoopieThreadsRequest
	GetNextToken() *string
	SetObjectId(v string) *ListLoopieThreadsRequest
	GetObjectId() *string
	SetObjectType(v string) *ListLoopieThreadsRequest
	GetObjectType() *string
	SetStatus(v string) *ListLoopieThreadsRequest
	GetStatus() *string
	SetThreadId(v string) *ListLoopieThreadsRequest
	GetThreadId() *string
}

type ListLoopieThreadsRequest struct {
	// Filters sessions by the name of the AgentSpace to which the sessions belong.
	//
	// example:
	//
	// demo-space
	Agentspace *string `json:"agentspace,omitempty" xml:"agentspace,omitempty"`
	// A reserved parameter. Omit this parameter when querying global assistant sessions.
	//
	// example:
	//
	// false
	IncludeMission *bool `json:"includeMission,omitempty" xml:"includeMission,omitempty"`
	// The maximum number of records to return per page.
	//
	// example:
	//
	// 20
	MaxResults *int32 `json:"maxResults,omitempty" xml:"maxResults,omitempty"`
	// The pagination token. Omit this parameter in the first query. For subsequent queries, pass the nextToken value from the previous response and keep the filter conditions unchanged.
	//
	// example:
	//
	// token-example-001
	NextToken *string `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
	// A reserved parameter. Omit this parameter when querying global assistant sessions.
	//
	// example:
	//
	// obj-abc123
	ObjectId *string `json:"objectId,omitempty" xml:"objectId,omitempty"`
	// A reserved parameter. Omit this parameter when querying global assistant sessions.
	//
	// example:
	//
	// resource
	ObjectType *string `json:"objectType,omitempty" xml:"objectType,omitempty"`
	// Filters sessions by status, such as active or archived. Sessions with completed conversations may have the archived status. Omit this parameter to query all historical sessions.
	//
	// example:
	//
	// active
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// Filters sessions by session ID.
	//
	// example:
	//
	// thread-abc123
	ThreadId *string `json:"threadId,omitempty" xml:"threadId,omitempty"`
}

func (s ListLoopieThreadsRequest) String() string {
	return dara.Prettify(s)
}

func (s ListLoopieThreadsRequest) GoString() string {
	return s.String()
}

func (s *ListLoopieThreadsRequest) GetAgentspace() *string {
	return s.Agentspace
}

func (s *ListLoopieThreadsRequest) GetIncludeMission() *bool {
	return s.IncludeMission
}

func (s *ListLoopieThreadsRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListLoopieThreadsRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *ListLoopieThreadsRequest) GetObjectId() *string {
	return s.ObjectId
}

func (s *ListLoopieThreadsRequest) GetObjectType() *string {
	return s.ObjectType
}

func (s *ListLoopieThreadsRequest) GetStatus() *string {
	return s.Status
}

func (s *ListLoopieThreadsRequest) GetThreadId() *string {
	return s.ThreadId
}

func (s *ListLoopieThreadsRequest) SetAgentspace(v string) *ListLoopieThreadsRequest {
	s.Agentspace = &v
	return s
}

func (s *ListLoopieThreadsRequest) SetIncludeMission(v bool) *ListLoopieThreadsRequest {
	s.IncludeMission = &v
	return s
}

func (s *ListLoopieThreadsRequest) SetMaxResults(v int32) *ListLoopieThreadsRequest {
	s.MaxResults = &v
	return s
}

func (s *ListLoopieThreadsRequest) SetNextToken(v string) *ListLoopieThreadsRequest {
	s.NextToken = &v
	return s
}

func (s *ListLoopieThreadsRequest) SetObjectId(v string) *ListLoopieThreadsRequest {
	s.ObjectId = &v
	return s
}

func (s *ListLoopieThreadsRequest) SetObjectType(v string) *ListLoopieThreadsRequest {
	s.ObjectType = &v
	return s
}

func (s *ListLoopieThreadsRequest) SetStatus(v string) *ListLoopieThreadsRequest {
	s.Status = &v
	return s
}

func (s *ListLoopieThreadsRequest) SetThreadId(v string) *ListLoopieThreadsRequest {
	s.ThreadId = &v
	return s
}

func (s *ListLoopieThreadsRequest) Validate() error {
	return dara.Validate(s)
}
