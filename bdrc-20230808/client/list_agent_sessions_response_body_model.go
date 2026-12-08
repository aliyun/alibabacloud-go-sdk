// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListAgentSessionsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *ListAgentSessionsResponseBodyData) *ListAgentSessionsResponseBody
	GetData() *ListAgentSessionsResponseBodyData
	SetRequestId(v string) *ListAgentSessionsResponseBody
	GetRequestId() *string
}

type ListAgentSessionsResponseBody struct {
	// The response data.
	Data *ListAgentSessionsResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// The unique identifier of the request.
	//
	// example:
	//
	// 700683DE-***-7DF9
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s ListAgentSessionsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListAgentSessionsResponseBody) GoString() string {
	return s.String()
}

func (s *ListAgentSessionsResponseBody) GetData() *ListAgentSessionsResponseBodyData {
	return s.Data
}

func (s *ListAgentSessionsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListAgentSessionsResponseBody) SetData(v *ListAgentSessionsResponseBodyData) *ListAgentSessionsResponseBody {
	s.Data = v
	return s
}

func (s *ListAgentSessionsResponseBody) SetRequestId(v string) *ListAgentSessionsResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListAgentSessionsResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListAgentSessionsResponseBodyData struct {
	// The response content.
	Content []*ListAgentSessionsResponseBodyDataContent `json:"Content,omitempty" xml:"Content,omitempty" type:"Repeated"`
	// The maximum number of results requested.
	//
	// example:
	//
	// 10
	MaxResults *int32 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// The pagination token.
	//
	// example:
	//
	// aWQjREVTQyMxMCMx
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
	// The total number of sessions.
	//
	// example:
	//
	// 2
	TotalCount *int32 `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
}

func (s ListAgentSessionsResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s ListAgentSessionsResponseBodyData) GoString() string {
	return s.String()
}

func (s *ListAgentSessionsResponseBodyData) GetContent() []*ListAgentSessionsResponseBodyDataContent {
	return s.Content
}

func (s *ListAgentSessionsResponseBodyData) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListAgentSessionsResponseBodyData) GetNextToken() *string {
	return s.NextToken
}

func (s *ListAgentSessionsResponseBodyData) GetTotalCount() *int32 {
	return s.TotalCount
}

func (s *ListAgentSessionsResponseBodyData) SetContent(v []*ListAgentSessionsResponseBodyDataContent) *ListAgentSessionsResponseBodyData {
	s.Content = v
	return s
}

func (s *ListAgentSessionsResponseBodyData) SetMaxResults(v int32) *ListAgentSessionsResponseBodyData {
	s.MaxResults = &v
	return s
}

func (s *ListAgentSessionsResponseBodyData) SetNextToken(v string) *ListAgentSessionsResponseBodyData {
	s.NextToken = &v
	return s
}

func (s *ListAgentSessionsResponseBodyData) SetTotalCount(v int32) *ListAgentSessionsResponseBodyData {
	s.TotalCount = &v
	return s
}

func (s *ListAgentSessionsResponseBodyData) Validate() error {
	if s.Content != nil {
		for _, item := range s.Content {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListAgentSessionsResponseBodyDataContent struct {
	// The time when the session was archived, in epoch seconds. A value of 0 indicates that the session is not archived.
	//
	// example:
	//
	// 0
	ArchivedTime *int64 `json:"ArchivedTime,omitempty" xml:"ArchivedTime,omitempty"`
	// The time when the session was created.
	//
	// example:
	//
	// 1764835200
	CreatedTime *int64 `json:"CreatedTime,omitempty" xml:"CreatedTime,omitempty"`
	// The time when the last user message was sent, in epoch seconds.
	//
	// example:
	//
	// 1764835200
	LastMessageTime *int64 `json:"LastMessageTime,omitempty" xml:"LastMessageTime,omitempty"`
	// The session ID.
	//
	// example:
	//
	// sess_00***i62s
	SessionId *string `json:"SessionId,omitempty" xml:"SessionId,omitempty"`
	// The session title.
	//
	// example:
	//
	// ECS file **	- inquiry
	Title *string `json:"Title,omitempty" xml:"Title,omitempty"`
}

func (s ListAgentSessionsResponseBodyDataContent) String() string {
	return dara.Prettify(s)
}

func (s ListAgentSessionsResponseBodyDataContent) GoString() string {
	return s.String()
}

func (s *ListAgentSessionsResponseBodyDataContent) GetArchivedTime() *int64 {
	return s.ArchivedTime
}

func (s *ListAgentSessionsResponseBodyDataContent) GetCreatedTime() *int64 {
	return s.CreatedTime
}

func (s *ListAgentSessionsResponseBodyDataContent) GetLastMessageTime() *int64 {
	return s.LastMessageTime
}

func (s *ListAgentSessionsResponseBodyDataContent) GetSessionId() *string {
	return s.SessionId
}

func (s *ListAgentSessionsResponseBodyDataContent) GetTitle() *string {
	return s.Title
}

func (s *ListAgentSessionsResponseBodyDataContent) SetArchivedTime(v int64) *ListAgentSessionsResponseBodyDataContent {
	s.ArchivedTime = &v
	return s
}

func (s *ListAgentSessionsResponseBodyDataContent) SetCreatedTime(v int64) *ListAgentSessionsResponseBodyDataContent {
	s.CreatedTime = &v
	return s
}

func (s *ListAgentSessionsResponseBodyDataContent) SetLastMessageTime(v int64) *ListAgentSessionsResponseBodyDataContent {
	s.LastMessageTime = &v
	return s
}

func (s *ListAgentSessionsResponseBodyDataContent) SetSessionId(v string) *ListAgentSessionsResponseBodyDataContent {
	s.SessionId = &v
	return s
}

func (s *ListAgentSessionsResponseBodyDataContent) SetTitle(v string) *ListAgentSessionsResponseBodyDataContent {
	s.Title = &v
	return s
}

func (s *ListAgentSessionsResponseBodyDataContent) Validate() error {
	return dara.Validate(s)
}
