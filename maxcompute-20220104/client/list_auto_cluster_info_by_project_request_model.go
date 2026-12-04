// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListAutoClusterInfoByProjectRequest interface {
	dara.Model
	String() string
	GoString() string
	SetOrder(v bool) *ListAutoClusterInfoByProjectRequest
	GetOrder() *bool
	SetPageNumber(v int64) *ListAutoClusterInfoByProjectRequest
	GetPageNumber() *int64
	SetPageSize(v int64) *ListAutoClusterInfoByProjectRequest
	GetPageSize() *int64
	SetSchema(v string) *ListAutoClusterInfoByProjectRequest
	GetSchema() *string
	SetSinceCreated(v bool) *ListAutoClusterInfoByProjectRequest
	GetSinceCreated() *bool
	SetSortField(v string) *ListAutoClusterInfoByProjectRequest
	GetSortField() *string
	SetTable(v string) *ListAutoClusterInfoByProjectRequest
	GetTable() *string
}

type ListAutoClusterInfoByProjectRequest struct {
	// Specifies the sort order. A value of true indicates ascending order. A value of false indicates descending order. Default value: false.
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
	// Specifies the scope of benefit statistics. A value of false indicates that the daily benefits in the latest batch of data are retrieved. A value of true indicates that the cumulative benefits after clustering is applied are calculated. Default value: false.
	SinceCreated *bool `json:"sinceCreated,omitempty" xml:"sinceCreated,omitempty"`
	// The sort field. Valid values: savedTime, savedCu, savedShuffle, benefitJobCount, and date. Default value: savedCu.
	//
	// example:
	//
	// savedCu
	SortField *string `json:"sortField,omitempty" xml:"sortField,omitempty"`
	// The name of the MaxCompute table.
	//
	// example:
	//
	// order_detail
	Table *string `json:"table,omitempty" xml:"table,omitempty"`
}

func (s ListAutoClusterInfoByProjectRequest) String() string {
	return dara.Prettify(s)
}

func (s ListAutoClusterInfoByProjectRequest) GoString() string {
	return s.String()
}

func (s *ListAutoClusterInfoByProjectRequest) GetOrder() *bool {
	return s.Order
}

func (s *ListAutoClusterInfoByProjectRequest) GetPageNumber() *int64 {
	return s.PageNumber
}

func (s *ListAutoClusterInfoByProjectRequest) GetPageSize() *int64 {
	return s.PageSize
}

func (s *ListAutoClusterInfoByProjectRequest) GetSchema() *string {
	return s.Schema
}

func (s *ListAutoClusterInfoByProjectRequest) GetSinceCreated() *bool {
	return s.SinceCreated
}

func (s *ListAutoClusterInfoByProjectRequest) GetSortField() *string {
	return s.SortField
}

func (s *ListAutoClusterInfoByProjectRequest) GetTable() *string {
	return s.Table
}

func (s *ListAutoClusterInfoByProjectRequest) SetOrder(v bool) *ListAutoClusterInfoByProjectRequest {
	s.Order = &v
	return s
}

func (s *ListAutoClusterInfoByProjectRequest) SetPageNumber(v int64) *ListAutoClusterInfoByProjectRequest {
	s.PageNumber = &v
	return s
}

func (s *ListAutoClusterInfoByProjectRequest) SetPageSize(v int64) *ListAutoClusterInfoByProjectRequest {
	s.PageSize = &v
	return s
}

func (s *ListAutoClusterInfoByProjectRequest) SetSchema(v string) *ListAutoClusterInfoByProjectRequest {
	s.Schema = &v
	return s
}

func (s *ListAutoClusterInfoByProjectRequest) SetSinceCreated(v bool) *ListAutoClusterInfoByProjectRequest {
	s.SinceCreated = &v
	return s
}

func (s *ListAutoClusterInfoByProjectRequest) SetSortField(v string) *ListAutoClusterInfoByProjectRequest {
	s.SortField = &v
	return s
}

func (s *ListAutoClusterInfoByProjectRequest) SetTable(v string) *ListAutoClusterInfoByProjectRequest {
	s.Table = &v
	return s
}

func (s *ListAutoClusterInfoByProjectRequest) Validate() error {
	return dara.Validate(s)
}
