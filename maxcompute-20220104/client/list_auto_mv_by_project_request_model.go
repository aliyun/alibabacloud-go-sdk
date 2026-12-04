// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListAutoMvByProjectRequest interface {
	dara.Model
	String() string
	GoString() string
	SetFrom(v string) *ListAutoMvByProjectRequest
	GetFrom() *string
	SetOrder(v string) *ListAutoMvByProjectRequest
	GetOrder() *string
	SetPageNumber(v int64) *ListAutoMvByProjectRequest
	GetPageNumber() *int64
	SetPageSize(v int64) *ListAutoMvByProjectRequest
	GetPageSize() *int64
	SetSortField(v string) *ListAutoMvByProjectRequest
	GetSortField() *string
	SetTo(v string) *ListAutoMvByProjectRequest
	GetTo() *string
}

type ListAutoMvByProjectRequest struct {
	// The start date for the statistics. The format is yyyyMMdd, and this date is included.
	//
	// This parameter is required.
	//
	// example:
	//
	// 20260101
	From *string `json:"from,omitempty" xml:"from,omitempty"`
	// The sort order. Valid values: asc for ascending order and desc for descending order. Default value: desc.
	//
	// example:
	//
	// desc
	Order *string `json:"order,omitempty" xml:"order,omitempty"`
	// The page number. Pages start from 1. Default value: 1.
	//
	// example:
	//
	// 1
	PageNumber *int64 `json:"pageNumber,omitempty" xml:"pageNumber,omitempty"`
	// The number of entries per page. Default value: 10.
	//
	// example:
	//
	// 10
	PageSize *int64 `json:"pageSize,omitempty" xml:"pageSize,omitempty"`
	// The sort field. Valid values: count, savedCu, savedCalculation, savedTime, createTime, and costStorage. Default value: count.
	//
	// example:
	//
	// count
	SortField *string `json:"sortField,omitempty" xml:"sortField,omitempty"`
	// The end date for the statistics. The format is yyyyMMdd, and this date is included. The value cannot be earlier than the value of the from parameter.
	//
	// This parameter is required.
	//
	// example:
	//
	// 20260107
	To *string `json:"to,omitempty" xml:"to,omitempty"`
}

func (s ListAutoMvByProjectRequest) String() string {
	return dara.Prettify(s)
}

func (s ListAutoMvByProjectRequest) GoString() string {
	return s.String()
}

func (s *ListAutoMvByProjectRequest) GetFrom() *string {
	return s.From
}

func (s *ListAutoMvByProjectRequest) GetOrder() *string {
	return s.Order
}

func (s *ListAutoMvByProjectRequest) GetPageNumber() *int64 {
	return s.PageNumber
}

func (s *ListAutoMvByProjectRequest) GetPageSize() *int64 {
	return s.PageSize
}

func (s *ListAutoMvByProjectRequest) GetSortField() *string {
	return s.SortField
}

func (s *ListAutoMvByProjectRequest) GetTo() *string {
	return s.To
}

func (s *ListAutoMvByProjectRequest) SetFrom(v string) *ListAutoMvByProjectRequest {
	s.From = &v
	return s
}

func (s *ListAutoMvByProjectRequest) SetOrder(v string) *ListAutoMvByProjectRequest {
	s.Order = &v
	return s
}

func (s *ListAutoMvByProjectRequest) SetPageNumber(v int64) *ListAutoMvByProjectRequest {
	s.PageNumber = &v
	return s
}

func (s *ListAutoMvByProjectRequest) SetPageSize(v int64) *ListAutoMvByProjectRequest {
	s.PageSize = &v
	return s
}

func (s *ListAutoMvByProjectRequest) SetSortField(v string) *ListAutoMvByProjectRequest {
	s.SortField = &v
	return s
}

func (s *ListAutoMvByProjectRequest) SetTo(v string) *ListAutoMvByProjectRequest {
	s.To = &v
	return s
}

func (s *ListAutoMvByProjectRequest) Validate() error {
	return dara.Validate(s)
}
