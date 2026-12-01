// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListDynamicImageJobsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetEndOfCreateTime(v string) *ListDynamicImageJobsRequest
	GetEndOfCreateTime() *string
	SetJobId(v string) *ListDynamicImageJobsRequest
	GetJobId() *string
	SetNextPageToken(v string) *ListDynamicImageJobsRequest
	GetNextPageToken() *string
	SetOrderBy(v string) *ListDynamicImageJobsRequest
	GetOrderBy() *string
	SetPageSize(v int32) *ListDynamicImageJobsRequest
	GetPageSize() *int32
	SetStartOfCreateTime(v string) *ListDynamicImageJobsRequest
	GetStartOfCreateTime() *string
	SetStatus(v string) *ListDynamicImageJobsRequest
	GetStatus() *string
}

type ListDynamicImageJobsRequest struct {
	// The end time of the creation time filter. The time is in ISO 8601 format and uses UTC (ending with Z).
	//
	// example:
	//
	// 2022-07-14T00:00:00Z
	EndOfCreateTime *string `json:"EndOfCreateTime,omitempty" xml:"EndOfCreateTime,omitempty"`
	// The task ID.
	//
	// example:
	//
	// ****cdb3e74639973036bc84****
	JobId *string `json:"JobId,omitempty" xml:"JobId,omitempty"`
	// The mark for the next page during continuous paging in a paged query.
	//
	// example:
	//
	// cdb3e74639973036bc84
	NextPageToken *string `json:"NextPageToken,omitempty" xml:"NextPageToken,omitempty"`
	// The sort order. Valid values:
	//
	// - CreateTimeAsc: Sorts by creation time in ascending order.
	//
	// - CreateTimeDesc: Sorts by creation time in descending order.
	//
	// example:
	//
	// CreateTimeDesc
	OrderBy *string `json:"OrderBy,omitempty" xml:"OrderBy,omitempty"`
	// The number of entries per page. Default value: 20. Maximum value: 100.
	//
	// example:
	//
	// 20
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The start time of the creation time filter. The time is in ISO 8601 format and uses UTC (ending with Z).
	//
	// example:
	//
	// 2022-07-12T00:00:00Z
	StartOfCreateTime *string `json:"StartOfCreateTime,omitempty" xml:"StartOfCreateTime,omitempty"`
	// The task status.
	//
	// example:
	//
	// Success
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
}

func (s ListDynamicImageJobsRequest) String() string {
	return dara.Prettify(s)
}

func (s ListDynamicImageJobsRequest) GoString() string {
	return s.String()
}

func (s *ListDynamicImageJobsRequest) GetEndOfCreateTime() *string {
	return s.EndOfCreateTime
}

func (s *ListDynamicImageJobsRequest) GetJobId() *string {
	return s.JobId
}

func (s *ListDynamicImageJobsRequest) GetNextPageToken() *string {
	return s.NextPageToken
}

func (s *ListDynamicImageJobsRequest) GetOrderBy() *string {
	return s.OrderBy
}

func (s *ListDynamicImageJobsRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListDynamicImageJobsRequest) GetStartOfCreateTime() *string {
	return s.StartOfCreateTime
}

func (s *ListDynamicImageJobsRequest) GetStatus() *string {
	return s.Status
}

func (s *ListDynamicImageJobsRequest) SetEndOfCreateTime(v string) *ListDynamicImageJobsRequest {
	s.EndOfCreateTime = &v
	return s
}

func (s *ListDynamicImageJobsRequest) SetJobId(v string) *ListDynamicImageJobsRequest {
	s.JobId = &v
	return s
}

func (s *ListDynamicImageJobsRequest) SetNextPageToken(v string) *ListDynamicImageJobsRequest {
	s.NextPageToken = &v
	return s
}

func (s *ListDynamicImageJobsRequest) SetOrderBy(v string) *ListDynamicImageJobsRequest {
	s.OrderBy = &v
	return s
}

func (s *ListDynamicImageJobsRequest) SetPageSize(v int32) *ListDynamicImageJobsRequest {
	s.PageSize = &v
	return s
}

func (s *ListDynamicImageJobsRequest) SetStartOfCreateTime(v string) *ListDynamicImageJobsRequest {
	s.StartOfCreateTime = &v
	return s
}

func (s *ListDynamicImageJobsRequest) SetStatus(v string) *ListDynamicImageJobsRequest {
	s.Status = &v
	return s
}

func (s *ListDynamicImageJobsRequest) Validate() error {
	return dara.Validate(s)
}
