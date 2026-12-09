// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListMemoriesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAgentId(v string) *ListMemoriesRequest
	GetAgentId() *string
	SetMaxResults(v int32) *ListMemoriesRequest
	GetMaxResults() *int32
	SetNextToken(v string) *ListMemoriesRequest
	GetNextToken() *string
	SetSessionId(v string) *ListMemoriesRequest
	GetSessionId() *string
	SetSource(v string) *ListMemoriesRequest
	GetSource() *string
	SetTeamId(v string) *ListMemoriesRequest
	GetTeamId() *string
	SetTypes(v string) *ListMemoriesRequest
	GetTypes() *string
	SetUpdatedAtFrom(v string) *ListMemoriesRequest
	GetUpdatedAtFrom() *string
	SetUpdatedAtTo(v string) *ListMemoriesRequest
	GetUpdatedAtTo() *string
	SetUserId(v string) *ListMemoriesRequest
	GetUserId() *string
	SetValid(v bool) *ListMemoriesRequest
	GetValid() *bool
}

type ListMemoriesRequest struct {
	// The agent ID defined by the caller. It cannot be empty when provided and can contain up to 128 UTF-8 bytes.
	//
	// example:
	//
	// agent-001
	AgentId *string `json:"agentId,omitempty" xml:"agentId,omitempty"`
	// The maximum number of records to return per page. Default value: 50. Valid values: 1 to 100.
	//
	// example:
	//
	// 50
	MaxResults *int32 `json:"maxResults,omitempty" xml:"maxResults,omitempty"`
	// The token for the next page. Omit this parameter for the first query. To query the next page, use the value returned in the previous response and keep other filtering conditions unchanged.
	//
	// example:
	//
	// eyJvZmZzZXQiOjEwfQ==
	NextToken *string `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
	// The session ID defined by the caller. It cannot be empty when provided and can contain up to 128 UTF-8 bytes.
	//
	// example:
	//
	// session-001
	SessionId *string `json:"sessionId,omitempty" xml:"sessionId,omitempty"`
	// The memory source used for filtering. Valid values: session_extraction, content_extraction, and direct.
	//
	// example:
	//
	// session_extraction
	Source *string `json:"source,omitempty" xml:"source,omitempty"`
	// The business team ID defined by the caller. It cannot be empty when provided and can contain up to 128 UTF-8 bytes.
	//
	// example:
	//
	// team-001
	TeamId *string `json:"teamId,omitempty" xml:"teamId,omitempty"`
	// The memory types used for filtering, passed as a JSON array string. Valid values: semantic, skill, user_profile, and session_summary. If this parameter is omitted or set to [], no filtering by type is applied.
	//
	// example:
	//
	// ["semantic"]
	Types *string `json:"types,omitempty" xml:"types,omitempty"`
	// The start time for filtering by update time, in RFC 3339 format with a time zone.
	//
	// example:
	//
	// 2026-09-23T10:00:00Z
	UpdatedAtFrom *string `json:"updatedAtFrom,omitempty" xml:"updatedAtFrom,omitempty"`
	// The end time for filtering by update time, in RFC 3339 format with a time zone.
	//
	// example:
	//
	// 2026-09-24T10:00:00Z
	UpdatedAtTo *string `json:"updatedAtTo,omitempty" xml:"updatedAtTo,omitempty"`
	// The business user ID defined by the caller. It cannot be empty when provided and can contain up to 128 UTF-8 bytes.
	//
	// example:
	//
	// user-001
	UserId *string `json:"userId,omitempty" xml:"userId,omitempty"`
	// Specifies whether the memory is valid. A value of false indicates that the memory is revoked and is excluded from valid memory retrieval.
	Valid *bool `json:"valid,omitempty" xml:"valid,omitempty"`
}

func (s ListMemoriesRequest) String() string {
	return dara.Prettify(s)
}

func (s ListMemoriesRequest) GoString() string {
	return s.String()
}

func (s *ListMemoriesRequest) GetAgentId() *string {
	return s.AgentId
}

func (s *ListMemoriesRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListMemoriesRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *ListMemoriesRequest) GetSessionId() *string {
	return s.SessionId
}

func (s *ListMemoriesRequest) GetSource() *string {
	return s.Source
}

func (s *ListMemoriesRequest) GetTeamId() *string {
	return s.TeamId
}

func (s *ListMemoriesRequest) GetTypes() *string {
	return s.Types
}

func (s *ListMemoriesRequest) GetUpdatedAtFrom() *string {
	return s.UpdatedAtFrom
}

func (s *ListMemoriesRequest) GetUpdatedAtTo() *string {
	return s.UpdatedAtTo
}

func (s *ListMemoriesRequest) GetUserId() *string {
	return s.UserId
}

func (s *ListMemoriesRequest) GetValid() *bool {
	return s.Valid
}

func (s *ListMemoriesRequest) SetAgentId(v string) *ListMemoriesRequest {
	s.AgentId = &v
	return s
}

func (s *ListMemoriesRequest) SetMaxResults(v int32) *ListMemoriesRequest {
	s.MaxResults = &v
	return s
}

func (s *ListMemoriesRequest) SetNextToken(v string) *ListMemoriesRequest {
	s.NextToken = &v
	return s
}

func (s *ListMemoriesRequest) SetSessionId(v string) *ListMemoriesRequest {
	s.SessionId = &v
	return s
}

func (s *ListMemoriesRequest) SetSource(v string) *ListMemoriesRequest {
	s.Source = &v
	return s
}

func (s *ListMemoriesRequest) SetTeamId(v string) *ListMemoriesRequest {
	s.TeamId = &v
	return s
}

func (s *ListMemoriesRequest) SetTypes(v string) *ListMemoriesRequest {
	s.Types = &v
	return s
}

func (s *ListMemoriesRequest) SetUpdatedAtFrom(v string) *ListMemoriesRequest {
	s.UpdatedAtFrom = &v
	return s
}

func (s *ListMemoriesRequest) SetUpdatedAtTo(v string) *ListMemoriesRequest {
	s.UpdatedAtTo = &v
	return s
}

func (s *ListMemoriesRequest) SetUserId(v string) *ListMemoriesRequest {
	s.UserId = &v
	return s
}

func (s *ListMemoriesRequest) SetValid(v bool) *ListMemoriesRequest {
	s.Valid = &v
	return s
}

func (s *ListMemoriesRequest) Validate() error {
	return dara.Validate(s)
}
