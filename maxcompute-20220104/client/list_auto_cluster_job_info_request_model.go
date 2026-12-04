// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListAutoClusterJobInfoRequest interface {
	dara.Model
	String() string
	GoString() string
	SetOrder(v bool) *ListAutoClusterJobInfoRequest
	GetOrder() *bool
	SetPageNumber(v int64) *ListAutoClusterJobInfoRequest
	GetPageNumber() *int64
	SetPageSize(v int64) *ListAutoClusterJobInfoRequest
	GetPageSize() *int64
	SetSchema(v string) *ListAutoClusterJobInfoRequest
	GetSchema() *string
	SetSinceCreated(v bool) *ListAutoClusterJobInfoRequest
	GetSinceCreated() *bool
	SetSortField(v string) *ListAutoClusterJobInfoRequest
	GetSortField() *string
}

type ListAutoClusterJobInfoRequest struct {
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
	// The name of the schema to which the table belongs.
	//
	// example:
	//
	// sales
	Schema *string `json:"schema,omitempty" xml:"schema,omitempty"`
	// The scope of benefit statistics. A value of false indicates that the daily benefits from the latest batch of data are retrieved. A value of true indicates that the cumulative benefits after auto-clustering is applied are calculated. Default value: false.
	SinceCreated *bool `json:"sinceCreated,omitempty" xml:"sinceCreated,omitempty"`
	// The sort field. Valid values: `savedTime`, `savedCu`, and `savedShuffle`. Default value: `savedCu`.
	//
	// example:
	//
	// savedCu
	SortField *string `json:"sortField,omitempty" xml:"sortField,omitempty"`
}

func (s ListAutoClusterJobInfoRequest) String() string {
	return dara.Prettify(s)
}

func (s ListAutoClusterJobInfoRequest) GoString() string {
	return s.String()
}

func (s *ListAutoClusterJobInfoRequest) GetOrder() *bool {
	return s.Order
}

func (s *ListAutoClusterJobInfoRequest) GetPageNumber() *int64 {
	return s.PageNumber
}

func (s *ListAutoClusterJobInfoRequest) GetPageSize() *int64 {
	return s.PageSize
}

func (s *ListAutoClusterJobInfoRequest) GetSchema() *string {
	return s.Schema
}

func (s *ListAutoClusterJobInfoRequest) GetSinceCreated() *bool {
	return s.SinceCreated
}

func (s *ListAutoClusterJobInfoRequest) GetSortField() *string {
	return s.SortField
}

func (s *ListAutoClusterJobInfoRequest) SetOrder(v bool) *ListAutoClusterJobInfoRequest {
	s.Order = &v
	return s
}

func (s *ListAutoClusterJobInfoRequest) SetPageNumber(v int64) *ListAutoClusterJobInfoRequest {
	s.PageNumber = &v
	return s
}

func (s *ListAutoClusterJobInfoRequest) SetPageSize(v int64) *ListAutoClusterJobInfoRequest {
	s.PageSize = &v
	return s
}

func (s *ListAutoClusterJobInfoRequest) SetSchema(v string) *ListAutoClusterJobInfoRequest {
	s.Schema = &v
	return s
}

func (s *ListAutoClusterJobInfoRequest) SetSinceCreated(v bool) *ListAutoClusterJobInfoRequest {
	s.SinceCreated = &v
	return s
}

func (s *ListAutoClusterJobInfoRequest) SetSortField(v string) *ListAutoClusterJobInfoRequest {
	s.SortField = &v
	return s
}

func (s *ListAutoClusterJobInfoRequest) Validate() error {
	return dara.Validate(s)
}
