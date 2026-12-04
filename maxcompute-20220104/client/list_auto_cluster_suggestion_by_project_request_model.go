// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListAutoClusterSuggestionByProjectRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDate(v string) *ListAutoClusterSuggestionByProjectRequest
	GetDate() *string
	SetOrder(v bool) *ListAutoClusterSuggestionByProjectRequest
	GetOrder() *bool
	SetPageNumber(v int64) *ListAutoClusterSuggestionByProjectRequest
	GetPageNumber() *int64
	SetPageSize(v int64) *ListAutoClusterSuggestionByProjectRequest
	GetPageSize() *int64
	SetSchema(v string) *ListAutoClusterSuggestionByProjectRequest
	GetSchema() *string
	SetSortField(v string) *ListAutoClusterSuggestionByProjectRequest
	GetSortField() *string
	SetTable(v string) *ListAutoClusterSuggestionByProjectRequest
	GetTable() *string
}

type ListAutoClusterSuggestionByProjectRequest struct {
	// The date of the analysis batch in the yyyyMMdd format. If this parameter is not specified, the latest batch of the corresponding dataset is used.
	//
	// example:
	//
	// 20251123
	Date *string `json:"date,omitempty" xml:"date,omitempty"`
	// The sort order. A value of true indicates ascending order, and a value of false indicates descending order. Default value: false.
	Order *bool `json:"order,omitempty" xml:"order,omitempty"`
	// The page number. Pages start from page 1. Default value: 1.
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
	// The field used for sorting. Valid values: score, savedShuffle, and bucketNum. Default value: score.
	//
	// example:
	//
	// score
	SortField *string `json:"sortField,omitempty" xml:"sortField,omitempty"`
	// The name of the MaxCompute table.
	//
	// example:
	//
	// order_detail
	Table *string `json:"table,omitempty" xml:"table,omitempty"`
}

func (s ListAutoClusterSuggestionByProjectRequest) String() string {
	return dara.Prettify(s)
}

func (s ListAutoClusterSuggestionByProjectRequest) GoString() string {
	return s.String()
}

func (s *ListAutoClusterSuggestionByProjectRequest) GetDate() *string {
	return s.Date
}

func (s *ListAutoClusterSuggestionByProjectRequest) GetOrder() *bool {
	return s.Order
}

func (s *ListAutoClusterSuggestionByProjectRequest) GetPageNumber() *int64 {
	return s.PageNumber
}

func (s *ListAutoClusterSuggestionByProjectRequest) GetPageSize() *int64 {
	return s.PageSize
}

func (s *ListAutoClusterSuggestionByProjectRequest) GetSchema() *string {
	return s.Schema
}

func (s *ListAutoClusterSuggestionByProjectRequest) GetSortField() *string {
	return s.SortField
}

func (s *ListAutoClusterSuggestionByProjectRequest) GetTable() *string {
	return s.Table
}

func (s *ListAutoClusterSuggestionByProjectRequest) SetDate(v string) *ListAutoClusterSuggestionByProjectRequest {
	s.Date = &v
	return s
}

func (s *ListAutoClusterSuggestionByProjectRequest) SetOrder(v bool) *ListAutoClusterSuggestionByProjectRequest {
	s.Order = &v
	return s
}

func (s *ListAutoClusterSuggestionByProjectRequest) SetPageNumber(v int64) *ListAutoClusterSuggestionByProjectRequest {
	s.PageNumber = &v
	return s
}

func (s *ListAutoClusterSuggestionByProjectRequest) SetPageSize(v int64) *ListAutoClusterSuggestionByProjectRequest {
	s.PageSize = &v
	return s
}

func (s *ListAutoClusterSuggestionByProjectRequest) SetSchema(v string) *ListAutoClusterSuggestionByProjectRequest {
	s.Schema = &v
	return s
}

func (s *ListAutoClusterSuggestionByProjectRequest) SetSortField(v string) *ListAutoClusterSuggestionByProjectRequest {
	s.SortField = &v
	return s
}

func (s *ListAutoClusterSuggestionByProjectRequest) SetTable(v string) *ListAutoClusterSuggestionByProjectRequest {
	s.Table = &v
	return s
}

func (s *ListAutoClusterSuggestionByProjectRequest) Validate() error {
	return dara.Validate(s)
}
