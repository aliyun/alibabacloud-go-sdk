// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListAutoMvRequest interface {
	dara.Model
	String() string
	GoString() string
	SetFrom(v string) *ListAutoMvRequest
	GetFrom() *string
	SetOrder(v string) *ListAutoMvRequest
	GetOrder() *string
	SetPageNumber(v int64) *ListAutoMvRequest
	GetPageNumber() *int64
	SetPageSize(v int64) *ListAutoMvRequest
	GetPageSize() *int64
	SetSortField(v string) *ListAutoMvRequest
	GetSortField() *string
	SetTo(v string) *ListAutoMvRequest
	GetTo() *string
}

type ListAutoMvRequest struct {
	// The start date for statistics in the yyyyMMdd format, inclusive.
	//
	// This parameter is required.
	//
	// example:
	//
	// 20260101
	From *string `json:"from,omitempty" xml:"from,omitempty"`
	// The sort order. Valid values:
	//
	// - asc: ascending order
	//
	// - desc: descending order
	//
	// Default value: desc.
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
	// The end date for statistics in the yyyyMMdd format, inclusive. The value cannot be earlier than from.
	//
	// This parameter is required.
	//
	// example:
	//
	// 20260107
	To *string `json:"to,omitempty" xml:"to,omitempty"`
}

func (s ListAutoMvRequest) String() string {
	return dara.Prettify(s)
}

func (s ListAutoMvRequest) GoString() string {
	return s.String()
}

func (s *ListAutoMvRequest) GetFrom() *string {
	return s.From
}

func (s *ListAutoMvRequest) GetOrder() *string {
	return s.Order
}

func (s *ListAutoMvRequest) GetPageNumber() *int64 {
	return s.PageNumber
}

func (s *ListAutoMvRequest) GetPageSize() *int64 {
	return s.PageSize
}

func (s *ListAutoMvRequest) GetSortField() *string {
	return s.SortField
}

func (s *ListAutoMvRequest) GetTo() *string {
	return s.To
}

func (s *ListAutoMvRequest) SetFrom(v string) *ListAutoMvRequest {
	s.From = &v
	return s
}

func (s *ListAutoMvRequest) SetOrder(v string) *ListAutoMvRequest {
	s.Order = &v
	return s
}

func (s *ListAutoMvRequest) SetPageNumber(v int64) *ListAutoMvRequest {
	s.PageNumber = &v
	return s
}

func (s *ListAutoMvRequest) SetPageSize(v int64) *ListAutoMvRequest {
	s.PageSize = &v
	return s
}

func (s *ListAutoMvRequest) SetSortField(v string) *ListAutoMvRequest {
	s.SortField = &v
	return s
}

func (s *ListAutoMvRequest) SetTo(v string) *ListAutoMvRequest {
	s.To = &v
	return s
}

func (s *ListAutoMvRequest) Validate() error {
	return dara.Validate(s)
}
