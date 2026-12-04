// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListAutoClusterSuggestionRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDate(v string) *ListAutoClusterSuggestionRequest
	GetDate() *string
	SetOrder(v bool) *ListAutoClusterSuggestionRequest
	GetOrder() *bool
	SetPageNumber(v int64) *ListAutoClusterSuggestionRequest
	GetPageNumber() *int64
	SetPageSize(v int64) *ListAutoClusterSuggestionRequest
	GetPageSize() *int64
	SetSortField(v string) *ListAutoClusterSuggestionRequest
	GetSortField() *string
}

type ListAutoClusterSuggestionRequest struct {
	// The date of the analysis batch in the yyyyMMdd format. If this parameter is not specified, the latest batch of the corresponding dataset is used.
	//
	// example:
	//
	// 20251123
	Date *string `json:"date,omitempty" xml:"date,omitempty"`
	// The sort order. A value of true indicates ascending order, and a value of false indicates descending order. Default value: false.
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
	// The sort field. Valid values: `score`, `savedShuffle`, and `bucketNum`. Default value: `score`.
	//
	// example:
	//
	// score
	SortField *string `json:"sortField,omitempty" xml:"sortField,omitempty"`
}

func (s ListAutoClusterSuggestionRequest) String() string {
	return dara.Prettify(s)
}

func (s ListAutoClusterSuggestionRequest) GoString() string {
	return s.String()
}

func (s *ListAutoClusterSuggestionRequest) GetDate() *string {
	return s.Date
}

func (s *ListAutoClusterSuggestionRequest) GetOrder() *bool {
	return s.Order
}

func (s *ListAutoClusterSuggestionRequest) GetPageNumber() *int64 {
	return s.PageNumber
}

func (s *ListAutoClusterSuggestionRequest) GetPageSize() *int64 {
	return s.PageSize
}

func (s *ListAutoClusterSuggestionRequest) GetSortField() *string {
	return s.SortField
}

func (s *ListAutoClusterSuggestionRequest) SetDate(v string) *ListAutoClusterSuggestionRequest {
	s.Date = &v
	return s
}

func (s *ListAutoClusterSuggestionRequest) SetOrder(v bool) *ListAutoClusterSuggestionRequest {
	s.Order = &v
	return s
}

func (s *ListAutoClusterSuggestionRequest) SetPageNumber(v int64) *ListAutoClusterSuggestionRequest {
	s.PageNumber = &v
	return s
}

func (s *ListAutoClusterSuggestionRequest) SetPageSize(v int64) *ListAutoClusterSuggestionRequest {
	s.PageSize = &v
	return s
}

func (s *ListAutoClusterSuggestionRequest) SetSortField(v string) *ListAutoClusterSuggestionRequest {
	s.SortField = &v
	return s
}

func (s *ListAutoClusterSuggestionRequest) Validate() error {
	return dara.Validate(s)
}
