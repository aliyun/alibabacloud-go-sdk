// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListAutoClusterInfoRequest interface {
	dara.Model
	String() string
	GoString() string
	SetOrder(v bool) *ListAutoClusterInfoRequest
	GetOrder() *bool
	SetPageNumber(v int64) *ListAutoClusterInfoRequest
	GetPageNumber() *int64
	SetPageSize(v int64) *ListAutoClusterInfoRequest
	GetPageSize() *int64
	SetSinceCreated(v bool) *ListAutoClusterInfoRequest
	GetSinceCreated() *bool
	SetSortField(v string) *ListAutoClusterInfoRequest
	GetSortField() *string
}

type ListAutoClusterInfoRequest struct {
	// The sort order. A value of true indicates ascending order. A value of false indicates descending order. Default value: false.
	Order *bool `json:"order,omitempty" xml:"order,omitempty"`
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
	// Specifies the scope of benefit statistics. A value of false indicates that the daily benefits from the latest batch of data are retrieved. A value of true indicates that the cumulative benefits after clustering is applied are calculated. Default value: false.
	SinceCreated *bool `json:"sinceCreated,omitempty" xml:"sinceCreated,omitempty"`
	// The sort field. Valid values: savedTime, savedCu, savedShuffle, benefitJobCount, and date. Default value: savedCu.
	//
	// example:
	//
	// savedCu
	SortField *string `json:"sortField,omitempty" xml:"sortField,omitempty"`
}

func (s ListAutoClusterInfoRequest) String() string {
	return dara.Prettify(s)
}

func (s ListAutoClusterInfoRequest) GoString() string {
	return s.String()
}

func (s *ListAutoClusterInfoRequest) GetOrder() *bool {
	return s.Order
}

func (s *ListAutoClusterInfoRequest) GetPageNumber() *int64 {
	return s.PageNumber
}

func (s *ListAutoClusterInfoRequest) GetPageSize() *int64 {
	return s.PageSize
}

func (s *ListAutoClusterInfoRequest) GetSinceCreated() *bool {
	return s.SinceCreated
}

func (s *ListAutoClusterInfoRequest) GetSortField() *string {
	return s.SortField
}

func (s *ListAutoClusterInfoRequest) SetOrder(v bool) *ListAutoClusterInfoRequest {
	s.Order = &v
	return s
}

func (s *ListAutoClusterInfoRequest) SetPageNumber(v int64) *ListAutoClusterInfoRequest {
	s.PageNumber = &v
	return s
}

func (s *ListAutoClusterInfoRequest) SetPageSize(v int64) *ListAutoClusterInfoRequest {
	s.PageSize = &v
	return s
}

func (s *ListAutoClusterInfoRequest) SetSinceCreated(v bool) *ListAutoClusterInfoRequest {
	s.SinceCreated = &v
	return s
}

func (s *ListAutoClusterInfoRequest) SetSortField(v string) *ListAutoClusterInfoRequest {
	s.SortField = &v
	return s
}

func (s *ListAutoClusterInfoRequest) Validate() error {
	return dara.Validate(s)
}
