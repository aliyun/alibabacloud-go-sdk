// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListMaterializedViewsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetFrom(v string) *ListMaterializedViewsRequest
	GetFrom() *string
	SetId(v string) *ListMaterializedViewsRequest
	GetId() *string
	SetMvFilter(v string) *ListMaterializedViewsRequest
	GetMvFilter() *string
	SetOrder(v string) *ListMaterializedViewsRequest
	GetOrder() *string
	SetOwner(v string) *ListMaterializedViewsRequest
	GetOwner() *string
	SetPageNumber(v int64) *ListMaterializedViewsRequest
	GetPageNumber() *int64
	SetPageSize(v int64) *ListMaterializedViewsRequest
	GetPageSize() *int64
	SetSortField(v string) *ListMaterializedViewsRequest
	GetSortField() *string
	SetStatus(v string) *ListMaterializedViewsRequest
	GetStatus() *string
	SetTo(v string) *ListMaterializedViewsRequest
	GetTo() *string
}

type ListMaterializedViewsRequest struct {
	// The start date of the query. The format is yyyyMMdd.
	//
	// example:
	//
	// 20261120
	From *string `json:"from,omitempty" xml:"from,omitempty"`
	// The filter condition for recommendation IDs. Separate multiple IDs with commas.
	//
	// example:
	//
	// a7b1d9e0f43c25a8
	Id *string `json:"id,omitempty" xml:"id,omitempty"`
	// The name prefix of the materialized view.
	//
	// example:
	//
	// mv_sales
	MvFilter *string `json:"mvFilter,omitempty" xml:"mvFilter,omitempty"`
	// The sort order. Valid values: asc (ascending order) and desc (descending order). Default value: desc.
	//
	// example:
	//
	// desc
	Order *string `json:"order,omitempty" xml:"order,omitempty"`
	// The owner of the materialized view.
	//
	// example:
	//
	// example_owner
	Owner *string `json:"owner,omitempty" xml:"owner,omitempty"`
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
	// The field used for sorting. Valid values: createTime, usedCount, savedCu, savedCalculation, savedTime, and the LastDay fields corresponding to the last four fields. Default value: createTime.
	//
	// example:
	//
	// createTime
	SortField *string `json:"sortField,omitempty" xml:"sortField,omitempty"`
	// The creation status used to filter materialized views. For example, CREATED indicates that the view is created, and CREATING indicates that the view is being created.
	//
	// example:
	//
	// CREATED
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// The end date of the query. The format is yyyyMMdd.
	//
	// example:
	//
	// 20261124
	To *string `json:"to,omitempty" xml:"to,omitempty"`
}

func (s ListMaterializedViewsRequest) String() string {
	return dara.Prettify(s)
}

func (s ListMaterializedViewsRequest) GoString() string {
	return s.String()
}

func (s *ListMaterializedViewsRequest) GetFrom() *string {
	return s.From
}

func (s *ListMaterializedViewsRequest) GetId() *string {
	return s.Id
}

func (s *ListMaterializedViewsRequest) GetMvFilter() *string {
	return s.MvFilter
}

func (s *ListMaterializedViewsRequest) GetOrder() *string {
	return s.Order
}

func (s *ListMaterializedViewsRequest) GetOwner() *string {
	return s.Owner
}

func (s *ListMaterializedViewsRequest) GetPageNumber() *int64 {
	return s.PageNumber
}

func (s *ListMaterializedViewsRequest) GetPageSize() *int64 {
	return s.PageSize
}

func (s *ListMaterializedViewsRequest) GetSortField() *string {
	return s.SortField
}

func (s *ListMaterializedViewsRequest) GetStatus() *string {
	return s.Status
}

func (s *ListMaterializedViewsRequest) GetTo() *string {
	return s.To
}

func (s *ListMaterializedViewsRequest) SetFrom(v string) *ListMaterializedViewsRequest {
	s.From = &v
	return s
}

func (s *ListMaterializedViewsRequest) SetId(v string) *ListMaterializedViewsRequest {
	s.Id = &v
	return s
}

func (s *ListMaterializedViewsRequest) SetMvFilter(v string) *ListMaterializedViewsRequest {
	s.MvFilter = &v
	return s
}

func (s *ListMaterializedViewsRequest) SetOrder(v string) *ListMaterializedViewsRequest {
	s.Order = &v
	return s
}

func (s *ListMaterializedViewsRequest) SetOwner(v string) *ListMaterializedViewsRequest {
	s.Owner = &v
	return s
}

func (s *ListMaterializedViewsRequest) SetPageNumber(v int64) *ListMaterializedViewsRequest {
	s.PageNumber = &v
	return s
}

func (s *ListMaterializedViewsRequest) SetPageSize(v int64) *ListMaterializedViewsRequest {
	s.PageSize = &v
	return s
}

func (s *ListMaterializedViewsRequest) SetSortField(v string) *ListMaterializedViewsRequest {
	s.SortField = &v
	return s
}

func (s *ListMaterializedViewsRequest) SetStatus(v string) *ListMaterializedViewsRequest {
	s.Status = &v
	return s
}

func (s *ListMaterializedViewsRequest) SetTo(v string) *ListMaterializedViewsRequest {
	s.To = &v
	return s
}

func (s *ListMaterializedViewsRequest) Validate() error {
	return dara.Validate(s)
}
