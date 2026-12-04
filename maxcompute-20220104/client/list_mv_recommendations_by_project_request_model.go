// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListMvRecommendationsByProjectRequest interface {
	dara.Model
	String() string
	GoString() string
	SetFrom(v string) *ListMvRecommendationsByProjectRequest
	GetFrom() *string
	SetOrder(v string) *ListMvRecommendationsByProjectRequest
	GetOrder() *string
	SetPageNumber(v int64) *ListMvRecommendationsByProjectRequest
	GetPageNumber() *int64
	SetPageSize(v int64) *ListMvRecommendationsByProjectRequest
	GetPageSize() *int64
	SetSortField(v string) *ListMvRecommendationsByProjectRequest
	GetSortField() *string
	SetTo(v string) *ListMvRecommendationsByProjectRequest
	GetTo() *string
	SetType(v string) *ListMvRecommendationsByProjectRequest
	GetType() *string
}

type ListMvRecommendationsByProjectRequest struct {
	// The start date of the recommendation analysis. The format is yyyyMMdd.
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
	// The end date of the recommendation analysis. The format is yyyyMMdd.
	//
	// example:
	//
	// 20261124
	To *string `json:"to,omitempty" xml:"to,omitempty"`
	// The operation types of the recommended SQL statement. A value of join indicates a join operation, and a value of aggregate indicates an aggregation operation. Separate multiple types with commas.
	//
	// example:
	//
	// aggregate
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
}

func (s ListMvRecommendationsByProjectRequest) String() string {
	return dara.Prettify(s)
}

func (s ListMvRecommendationsByProjectRequest) GoString() string {
	return s.String()
}

func (s *ListMvRecommendationsByProjectRequest) GetFrom() *string {
	return s.From
}

func (s *ListMvRecommendationsByProjectRequest) GetOrder() *string {
	return s.Order
}

func (s *ListMvRecommendationsByProjectRequest) GetPageNumber() *int64 {
	return s.PageNumber
}

func (s *ListMvRecommendationsByProjectRequest) GetPageSize() *int64 {
	return s.PageSize
}

func (s *ListMvRecommendationsByProjectRequest) GetSortField() *string {
	return s.SortField
}

func (s *ListMvRecommendationsByProjectRequest) GetTo() *string {
	return s.To
}

func (s *ListMvRecommendationsByProjectRequest) GetType() *string {
	return s.Type
}

func (s *ListMvRecommendationsByProjectRequest) SetFrom(v string) *ListMvRecommendationsByProjectRequest {
	s.From = &v
	return s
}

func (s *ListMvRecommendationsByProjectRequest) SetOrder(v string) *ListMvRecommendationsByProjectRequest {
	s.Order = &v
	return s
}

func (s *ListMvRecommendationsByProjectRequest) SetPageNumber(v int64) *ListMvRecommendationsByProjectRequest {
	s.PageNumber = &v
	return s
}

func (s *ListMvRecommendationsByProjectRequest) SetPageSize(v int64) *ListMvRecommendationsByProjectRequest {
	s.PageSize = &v
	return s
}

func (s *ListMvRecommendationsByProjectRequest) SetSortField(v string) *ListMvRecommendationsByProjectRequest {
	s.SortField = &v
	return s
}

func (s *ListMvRecommendationsByProjectRequest) SetTo(v string) *ListMvRecommendationsByProjectRequest {
	s.To = &v
	return s
}

func (s *ListMvRecommendationsByProjectRequest) SetType(v string) *ListMvRecommendationsByProjectRequest {
	s.Type = &v
	return s
}

func (s *ListMvRecommendationsByProjectRequest) Validate() error {
	return dara.Validate(s)
}
