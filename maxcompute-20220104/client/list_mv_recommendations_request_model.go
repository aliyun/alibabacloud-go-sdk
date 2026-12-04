// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListMvRecommendationsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetFrom(v string) *ListMvRecommendationsRequest
	GetFrom() *string
	SetOrder(v string) *ListMvRecommendationsRequest
	GetOrder() *string
	SetPageNumber(v int64) *ListMvRecommendationsRequest
	GetPageNumber() *int64
	SetPageSize(v int64) *ListMvRecommendationsRequest
	GetPageSize() *int64
	SetSortField(v string) *ListMvRecommendationsRequest
	GetSortField() *string
	SetTo(v string) *ListMvRecommendationsRequest
	GetTo() *string
	SetType(v string) *ListMvRecommendationsRequest
	GetType() *string
}

type ListMvRecommendationsRequest struct {
	// The start date of the recommendation analysis. Format: yyyyMMdd.
	//
	// example:
	//
	// 20261120
	From *string `json:"from,omitempty" xml:"from,omitempty"`
	// The sort order. Valid values: asc for ascending order, and desc for descending order. Default value: desc.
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
	// The number of entries per page. The value must be a positive integer. Default value: 10.
	//
	// example:
	//
	// 10
	PageSize *int64 `json:"pageSize,omitempty" xml:"pageSize,omitempty"`
	// The field used for sorting. Valid values: score, level, inputSize, complexity, calculation, affectInstanceCount, and ds. Default value: score.
	//
	// example:
	//
	// score
	SortField *string `json:"sortField,omitempty" xml:"sortField,omitempty"`
	// The end date of the recommendation analysis. Format: yyyyMMdd.
	//
	// example:
	//
	// 20261124
	To *string `json:"to,omitempty" xml:"to,omitempty"`
	// The operation types of the recommended SQL statements. A value of join indicates a join operation, and a value of aggregate indicates an aggregation operation. Separate multiple types with commas.
	//
	// example:
	//
	// aggregate
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
}

func (s ListMvRecommendationsRequest) String() string {
	return dara.Prettify(s)
}

func (s ListMvRecommendationsRequest) GoString() string {
	return s.String()
}

func (s *ListMvRecommendationsRequest) GetFrom() *string {
	return s.From
}

func (s *ListMvRecommendationsRequest) GetOrder() *string {
	return s.Order
}

func (s *ListMvRecommendationsRequest) GetPageNumber() *int64 {
	return s.PageNumber
}

func (s *ListMvRecommendationsRequest) GetPageSize() *int64 {
	return s.PageSize
}

func (s *ListMvRecommendationsRequest) GetSortField() *string {
	return s.SortField
}

func (s *ListMvRecommendationsRequest) GetTo() *string {
	return s.To
}

func (s *ListMvRecommendationsRequest) GetType() *string {
	return s.Type
}

func (s *ListMvRecommendationsRequest) SetFrom(v string) *ListMvRecommendationsRequest {
	s.From = &v
	return s
}

func (s *ListMvRecommendationsRequest) SetOrder(v string) *ListMvRecommendationsRequest {
	s.Order = &v
	return s
}

func (s *ListMvRecommendationsRequest) SetPageNumber(v int64) *ListMvRecommendationsRequest {
	s.PageNumber = &v
	return s
}

func (s *ListMvRecommendationsRequest) SetPageSize(v int64) *ListMvRecommendationsRequest {
	s.PageSize = &v
	return s
}

func (s *ListMvRecommendationsRequest) SetSortField(v string) *ListMvRecommendationsRequest {
	s.SortField = &v
	return s
}

func (s *ListMvRecommendationsRequest) SetTo(v string) *ListMvRecommendationsRequest {
	s.To = &v
	return s
}

func (s *ListMvRecommendationsRequest) SetType(v string) *ListMvRecommendationsRequest {
	s.Type = &v
	return s
}

func (s *ListMvRecommendationsRequest) Validate() error {
	return dara.Validate(s)
}
