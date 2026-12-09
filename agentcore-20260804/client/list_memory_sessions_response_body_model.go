// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListMemorySessionsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *ListMemorySessionsResponseBody
	GetCode() *string
	SetHttpStatusCode(v int32) *ListMemorySessionsResponseBody
	GetHttpStatusCode() *int32
	SetItems(v []*ListMemorySessionsResponseBodyItems) *ListMemorySessionsResponseBody
	GetItems() []*ListMemorySessionsResponseBodyItems
	SetMaxResults(v int32) *ListMemorySessionsResponseBody
	GetMaxResults() *int32
	SetMessage(v string) *ListMemorySessionsResponseBody
	GetMessage() *string
	SetNextToken(v string) *ListMemorySessionsResponseBody
	GetNextToken() *string
	SetRequestId(v string) *ListMemorySessionsResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *ListMemorySessionsResponseBody
	GetSuccess() *bool
	SetTotalCount(v int64) *ListMemorySessionsResponseBody
	GetTotalCount() *int64
}

type ListMemorySessionsResponseBody struct {
	// The code of the request processing result.
	//
	// example:
	//
	// SUCCESS
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// The HTTP status code corresponding to the request processing result.
	//
	// example:
	//
	// 200
	HttpStatusCode *int32 `json:"httpStatusCode,omitempty" xml:"httpStatusCode,omitempty"`
	// A record on the current page.
	Items []*ListMemorySessionsResponseBodyItems `json:"items,omitempty" xml:"items,omitempty" type:"Repeated"`
	// The maximum number of records to return per page. Default value: 100. Valid values: 1 to 100.
	//
	// example:
	//
	// 100
	MaxResults *int32 `json:"maxResults,omitempty" xml:"maxResults,omitempty"`
	// The description of the request processing result.
	//
	// example:
	//
	// success
	Message *string `json:"message,omitempty" xml:"message,omitempty"`
	// The token for the next page. If this parameter is not returned, no more results are available.
	//
	// example:
	//
	// eyJvZmZzZXQiOjEwMH0=
	NextToken *string `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
	// The unique ID of the request. You can provide this value when troubleshooting call issues.
	//
	// example:
	//
	// 01A00000-0000-0000-0000-000000000001
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// Indicates whether the request is successful.
	Success *bool `json:"success,omitempty" xml:"success,omitempty"`
	// The total number of records that meet the filter conditions. This field may be empty if statistics are not provided.
	//
	// example:
	//
	// 20
	TotalCount *int64 `json:"totalCount,omitempty" xml:"totalCount,omitempty"`
}

func (s ListMemorySessionsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListMemorySessionsResponseBody) GoString() string {
	return s.String()
}

func (s *ListMemorySessionsResponseBody) GetCode() *string {
	return s.Code
}

func (s *ListMemorySessionsResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *ListMemorySessionsResponseBody) GetItems() []*ListMemorySessionsResponseBodyItems {
	return s.Items
}

func (s *ListMemorySessionsResponseBody) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListMemorySessionsResponseBody) GetMessage() *string {
	return s.Message
}

func (s *ListMemorySessionsResponseBody) GetNextToken() *string {
	return s.NextToken
}

func (s *ListMemorySessionsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListMemorySessionsResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *ListMemorySessionsResponseBody) GetTotalCount() *int64 {
	return s.TotalCount
}

func (s *ListMemorySessionsResponseBody) SetCode(v string) *ListMemorySessionsResponseBody {
	s.Code = &v
	return s
}

func (s *ListMemorySessionsResponseBody) SetHttpStatusCode(v int32) *ListMemorySessionsResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *ListMemorySessionsResponseBody) SetItems(v []*ListMemorySessionsResponseBodyItems) *ListMemorySessionsResponseBody {
	s.Items = v
	return s
}

func (s *ListMemorySessionsResponseBody) SetMaxResults(v int32) *ListMemorySessionsResponseBody {
	s.MaxResults = &v
	return s
}

func (s *ListMemorySessionsResponseBody) SetMessage(v string) *ListMemorySessionsResponseBody {
	s.Message = &v
	return s
}

func (s *ListMemorySessionsResponseBody) SetNextToken(v string) *ListMemorySessionsResponseBody {
	s.NextToken = &v
	return s
}

func (s *ListMemorySessionsResponseBody) SetRequestId(v string) *ListMemorySessionsResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListMemorySessionsResponseBody) SetSuccess(v bool) *ListMemorySessionsResponseBody {
	s.Success = &v
	return s
}

func (s *ListMemorySessionsResponseBody) SetTotalCount(v int64) *ListMemorySessionsResponseBody {
	s.TotalCount = &v
	return s
}

func (s *ListMemorySessionsResponseBody) Validate() error {
	if s.Items != nil {
		for _, item := range s.Items {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListMemorySessionsResponseBodyItems struct {
	// The agent ID defined by the caller. If specified, it cannot be empty and can be up to 128 UTF-8 bytes in length.
	//
	// example:
	//
	// agent-001
	AgentId *string `json:"agentId,omitempty" xml:"agentId,omitempty"`
	// The creation time in RFC 3339 format with time zone.
	//
	// example:
	//
	// 2026-09-23T10:00:00Z
	CreatedAt *string `json:"createdAt,omitempty" xml:"createdAt,omitempty"`
	// The string key-value tags set by the caller. A maximum of 16 tags are supported. A key can be up to 64 Unicode characters in length, and a value can be up to 1,024 Unicode characters in length. Empty strings are allowed. Nested objects or arrays are not supported.
	//
	// example:
	//
	// {"topic":"hiking"}
	Metadata map[string]*string `json:"metadata,omitempty" xml:"metadata,omitempty"`
	// The session ID defined by the caller. If specified, it cannot be empty and can be up to 128 UTF-8 bytes in length.
	//
	// example:
	//
	// session-001
	SessionId *string `json:"sessionId,omitempty" xml:"sessionId,omitempty"`
	// The business team ID defined by the caller. If specified, it cannot be empty and can be up to 128 UTF-8 bytes in length.
	//
	// example:
	//
	// team-001
	TeamId *string `json:"teamId,omitempty" xml:"teamId,omitempty"`
	// The title of the session.
	//
	// example:
	//
	// Travel plan
	Title *string `json:"title,omitempty" xml:"title,omitempty"`
	// The business user ID defined by the caller. If specified, it cannot be empty and can be up to 128 UTF-8 bytes in length.
	//
	// example:
	//
	// user-001
	UserId *string `json:"userId,omitempty" xml:"userId,omitempty"`
}

func (s ListMemorySessionsResponseBodyItems) String() string {
	return dara.Prettify(s)
}

func (s ListMemorySessionsResponseBodyItems) GoString() string {
	return s.String()
}

func (s *ListMemorySessionsResponseBodyItems) GetAgentId() *string {
	return s.AgentId
}

func (s *ListMemorySessionsResponseBodyItems) GetCreatedAt() *string {
	return s.CreatedAt
}

func (s *ListMemorySessionsResponseBodyItems) GetMetadata() map[string]*string {
	return s.Metadata
}

func (s *ListMemorySessionsResponseBodyItems) GetSessionId() *string {
	return s.SessionId
}

func (s *ListMemorySessionsResponseBodyItems) GetTeamId() *string {
	return s.TeamId
}

func (s *ListMemorySessionsResponseBodyItems) GetTitle() *string {
	return s.Title
}

func (s *ListMemorySessionsResponseBodyItems) GetUserId() *string {
	return s.UserId
}

func (s *ListMemorySessionsResponseBodyItems) SetAgentId(v string) *ListMemorySessionsResponseBodyItems {
	s.AgentId = &v
	return s
}

func (s *ListMemorySessionsResponseBodyItems) SetCreatedAt(v string) *ListMemorySessionsResponseBodyItems {
	s.CreatedAt = &v
	return s
}

func (s *ListMemorySessionsResponseBodyItems) SetMetadata(v map[string]*string) *ListMemorySessionsResponseBodyItems {
	s.Metadata = v
	return s
}

func (s *ListMemorySessionsResponseBodyItems) SetSessionId(v string) *ListMemorySessionsResponseBodyItems {
	s.SessionId = &v
	return s
}

func (s *ListMemorySessionsResponseBodyItems) SetTeamId(v string) *ListMemorySessionsResponseBodyItems {
	s.TeamId = &v
	return s
}

func (s *ListMemorySessionsResponseBodyItems) SetTitle(v string) *ListMemorySessionsResponseBodyItems {
	s.Title = &v
	return s
}

func (s *ListMemorySessionsResponseBodyItems) SetUserId(v string) *ListMemorySessionsResponseBodyItems {
	s.UserId = &v
	return s
}

func (s *ListMemorySessionsResponseBodyItems) Validate() error {
	return dara.Validate(s)
}
