// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListMaterializedViewJobInfoRequest interface {
	dara.Model
	String() string
	GoString() string
	SetFrom(v string) *ListMaterializedViewJobInfoRequest
	GetFrom() *string
	SetPageNumber(v int64) *ListMaterializedViewJobInfoRequest
	GetPageNumber() *int64
	SetPageSize(v int64) *ListMaterializedViewJobInfoRequest
	GetPageSize() *int64
}

type ListMaterializedViewJobInfoRequest struct {
	// The start date for job statistics, including the current day. If this parameter is omitted, the query starts from 5 days before the current date. The format is yyyyMMdd.
	//
	// example:
	//
	// 20261120
	From *string `json:"from,omitempty" xml:"from,omitempty"`
	// The page number. Pages start from 1. Default value: 1.
	//
	// example:
	//
	// 1
	PageNumber *int64 `json:"pageNumber,omitempty" xml:"pageNumber,omitempty"`
	// The number of entries per page. The value must be a positive integer. Default value: 10.
	//
	// example:
	//
	// 10
	PageSize *int64 `json:"pageSize,omitempty" xml:"pageSize,omitempty"`
}

func (s ListMaterializedViewJobInfoRequest) String() string {
	return dara.Prettify(s)
}

func (s ListMaterializedViewJobInfoRequest) GoString() string {
	return s.String()
}

func (s *ListMaterializedViewJobInfoRequest) GetFrom() *string {
	return s.From
}

func (s *ListMaterializedViewJobInfoRequest) GetPageNumber() *int64 {
	return s.PageNumber
}

func (s *ListMaterializedViewJobInfoRequest) GetPageSize() *int64 {
	return s.PageSize
}

func (s *ListMaterializedViewJobInfoRequest) SetFrom(v string) *ListMaterializedViewJobInfoRequest {
	s.From = &v
	return s
}

func (s *ListMaterializedViewJobInfoRequest) SetPageNumber(v int64) *ListMaterializedViewJobInfoRequest {
	s.PageNumber = &v
	return s
}

func (s *ListMaterializedViewJobInfoRequest) SetPageSize(v int64) *ListMaterializedViewJobInfoRequest {
	s.PageSize = &v
	return s
}

func (s *ListMaterializedViewJobInfoRequest) Validate() error {
	return dara.Validate(s)
}
