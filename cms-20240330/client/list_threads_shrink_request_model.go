// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListThreadsShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetFilterShrink(v string) *ListThreadsShrinkRequest
	GetFilterShrink() *string
	SetIncludeMission(v bool) *ListThreadsShrinkRequest
	GetIncludeMission() *bool
	SetMaxResults(v int64) *ListThreadsShrinkRequest
	GetMaxResults() *int64
	SetNextToken(v string) *ListThreadsShrinkRequest
	GetNextToken() *string
	SetStatus(v string) *ListThreadsShrinkRequest
	GetStatus() *string
	SetThreadId(v string) *ListThreadsShrinkRequest
	GetThreadId() *string
}

type ListThreadsShrinkRequest struct {
	// The filter conditions for the query. If this parameter is not specified, all threads under the instance are queried.
	FilterShrink *string `json:"filter,omitempty" xml:"filter,omitempty"`
	// Specifies whether to include threads created by missions.
	IncludeMission *bool `json:"includeMission,omitempty" xml:"includeMission,omitempty"`
	// The maximum number of results to return. Maximum value: 200.
	//
	// example:
	//
	// 20
	MaxResults *int64 `json:"maxResults,omitempty" xml:"maxResults,omitempty"`
	// The pagination token.
	//
	// example:
	//
	// L68HAD9z4e4W2QIJYR36YbUC9VDyYQm5PoeS2XlAdOFI17K4cy1dVtowlRBHAVP8
	NextToken *string `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
	// The session status.
	//
	// example:
	//
	// active
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// The session ID.
	//
	// example:
	//
	// thread-123123
	ThreadId *string `json:"threadId,omitempty" xml:"threadId,omitempty"`
}

func (s ListThreadsShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s ListThreadsShrinkRequest) GoString() string {
	return s.String()
}

func (s *ListThreadsShrinkRequest) GetFilterShrink() *string {
	return s.FilterShrink
}

func (s *ListThreadsShrinkRequest) GetIncludeMission() *bool {
	return s.IncludeMission
}

func (s *ListThreadsShrinkRequest) GetMaxResults() *int64 {
	return s.MaxResults
}

func (s *ListThreadsShrinkRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *ListThreadsShrinkRequest) GetStatus() *string {
	return s.Status
}

func (s *ListThreadsShrinkRequest) GetThreadId() *string {
	return s.ThreadId
}

func (s *ListThreadsShrinkRequest) SetFilterShrink(v string) *ListThreadsShrinkRequest {
	s.FilterShrink = &v
	return s
}

func (s *ListThreadsShrinkRequest) SetIncludeMission(v bool) *ListThreadsShrinkRequest {
	s.IncludeMission = &v
	return s
}

func (s *ListThreadsShrinkRequest) SetMaxResults(v int64) *ListThreadsShrinkRequest {
	s.MaxResults = &v
	return s
}

func (s *ListThreadsShrinkRequest) SetNextToken(v string) *ListThreadsShrinkRequest {
	s.NextToken = &v
	return s
}

func (s *ListThreadsShrinkRequest) SetStatus(v string) *ListThreadsShrinkRequest {
	s.Status = &v
	return s
}

func (s *ListThreadsShrinkRequest) SetThreadId(v string) *ListThreadsShrinkRequest {
	s.ThreadId = &v
	return s
}

func (s *ListThreadsShrinkRequest) Validate() error {
	return dara.Validate(s)
}
