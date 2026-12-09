// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListRLSamplesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetEndTime(v string) *ListRLSamplesRequest
	GetEndTime() *string
	SetPageNumber(v int32) *ListRLSamplesRequest
	GetPageNumber() *int32
	SetPageSize(v int32) *ListRLSamplesRequest
	GetPageSize() *int32
	SetStartTime(v string) *ListRLSamplesRequest
	GetStartTime() *string
}

type ListRLSamplesRequest struct {
	// The end time of the query window in UTC RFC 3339 format. Default value: the current time.
	//
	// example:
	//
	// 2026-08-07T00:00:00Z
	EndTime *string `json:"EndTime,omitempty" xml:"EndTime,omitempty"`
	// The page number, starting from 1. This parameter must be specified together with PageSize. If neither parameter is specified, the default values PageNumber=1 and PageSize=10 are used.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The number of entries per page. Maximum value: 1000. This parameter must be specified together with PageNumber. If neither parameter is specified, the default value 10 is used.
	//
	// example:
	//
	// 50
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The start time of the query window in UTC RFC 3339 format. Default value: 7 days before the end time.
	//
	// example:
	//
	// 2026-08-04T00:00:00Z
	StartTime *string `json:"StartTime,omitempty" xml:"StartTime,omitempty"`
}

func (s ListRLSamplesRequest) String() string {
	return dara.Prettify(s)
}

func (s ListRLSamplesRequest) GoString() string {
	return s.String()
}

func (s *ListRLSamplesRequest) GetEndTime() *string {
	return s.EndTime
}

func (s *ListRLSamplesRequest) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *ListRLSamplesRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListRLSamplesRequest) GetStartTime() *string {
	return s.StartTime
}

func (s *ListRLSamplesRequest) SetEndTime(v string) *ListRLSamplesRequest {
	s.EndTime = &v
	return s
}

func (s *ListRLSamplesRequest) SetPageNumber(v int32) *ListRLSamplesRequest {
	s.PageNumber = &v
	return s
}

func (s *ListRLSamplesRequest) SetPageSize(v int32) *ListRLSamplesRequest {
	s.PageSize = &v
	return s
}

func (s *ListRLSamplesRequest) SetStartTime(v string) *ListRLSamplesRequest {
	s.StartTime = &v
	return s
}

func (s *ListRLSamplesRequest) Validate() error {
	return dara.Validate(s)
}
