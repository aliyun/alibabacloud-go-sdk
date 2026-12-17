// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListOptimizeRunsShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetFiltersShrink(v string) *ListOptimizeRunsShrinkRequest
	GetFiltersShrink() *string
	SetMaxResults(v int32) *ListOptimizeRunsShrinkRequest
	GetMaxResults() *int32
	SetNextToken(v string) *ListOptimizeRunsShrinkRequest
	GetNextToken() *string
	SetStatus(v string) *ListOptimizeRunsShrinkRequest
	GetStatus() *string
	SetWindowStartTimeBegin(v int64) *ListOptimizeRunsShrinkRequest
	GetWindowStartTimeBegin() *int64
	SetWindowStartTimeEnd(v int64) *ListOptimizeRunsShrinkRequest
	GetWindowStartTimeEnd() *int64
}

type ListOptimizeRunsShrinkRequest struct {
	// The available filter keys are determined by the task type. For example, BenchmarkRegression supports runScope, businessStatus, and triggerSource.
	//
	// example:
	//
	// {"runScope":"full"}
	FiltersShrink *string `json:"filters,omitempty" xml:"filters,omitempty"`
	// The maximum number of entries to return. Default value: 20. Maximum value: 100.
	//
	// example:
	//
	// 20
	MaxResults *int32 `json:"maxResults,omitempty" xml:"maxResults,omitempty"`
	// The pagination token.
	//
	// example:
	//
	// MTIzNDU2Nzg5MA==
	NextToken *string `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
	// Filters the results by status.
	//
	// example:
	//
	// Succeeded
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// The lower bound of the window start time, in UNIX seconds.
	//
	// example:
	//
	// 1786432688
	WindowStartTimeBegin *int64 `json:"windowStartTimeBegin,omitempty" xml:"windowStartTimeBegin,omitempty"`
	// The upper bound of the window start time, in UNIX seconds.
	//
	// example:
	//
	// 1786432690
	WindowStartTimeEnd *int64 `json:"windowStartTimeEnd,omitempty" xml:"windowStartTimeEnd,omitempty"`
}

func (s ListOptimizeRunsShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s ListOptimizeRunsShrinkRequest) GoString() string {
	return s.String()
}

func (s *ListOptimizeRunsShrinkRequest) GetFiltersShrink() *string {
	return s.FiltersShrink
}

func (s *ListOptimizeRunsShrinkRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListOptimizeRunsShrinkRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *ListOptimizeRunsShrinkRequest) GetStatus() *string {
	return s.Status
}

func (s *ListOptimizeRunsShrinkRequest) GetWindowStartTimeBegin() *int64 {
	return s.WindowStartTimeBegin
}

func (s *ListOptimizeRunsShrinkRequest) GetWindowStartTimeEnd() *int64 {
	return s.WindowStartTimeEnd
}

func (s *ListOptimizeRunsShrinkRequest) SetFiltersShrink(v string) *ListOptimizeRunsShrinkRequest {
	s.FiltersShrink = &v
	return s
}

func (s *ListOptimizeRunsShrinkRequest) SetMaxResults(v int32) *ListOptimizeRunsShrinkRequest {
	s.MaxResults = &v
	return s
}

func (s *ListOptimizeRunsShrinkRequest) SetNextToken(v string) *ListOptimizeRunsShrinkRequest {
	s.NextToken = &v
	return s
}

func (s *ListOptimizeRunsShrinkRequest) SetStatus(v string) *ListOptimizeRunsShrinkRequest {
	s.Status = &v
	return s
}

func (s *ListOptimizeRunsShrinkRequest) SetWindowStartTimeBegin(v int64) *ListOptimizeRunsShrinkRequest {
	s.WindowStartTimeBegin = &v
	return s
}

func (s *ListOptimizeRunsShrinkRequest) SetWindowStartTimeEnd(v int64) *ListOptimizeRunsShrinkRequest {
	s.WindowStartTimeEnd = &v
	return s
}

func (s *ListOptimizeRunsShrinkRequest) Validate() error {
	return dara.Validate(s)
}
