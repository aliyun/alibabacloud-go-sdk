// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListProjectMvRecommendationsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetFrom(v string) *ListProjectMvRecommendationsRequest
	GetFrom() *string
	SetOrder(v string) *ListProjectMvRecommendationsRequest
	GetOrder() *string
	SetPageNumber(v int64) *ListProjectMvRecommendationsRequest
	GetPageNumber() *int64
	SetPageSize(v int64) *ListProjectMvRecommendationsRequest
	GetPageSize() *int64
	SetSortField(v string) *ListProjectMvRecommendationsRequest
	GetSortField() *string
	SetTableName(v string) *ListProjectMvRecommendationsRequest
	GetTableName() *string
	SetTo(v string) *ListProjectMvRecommendationsRequest
	GetTo() *string
	SetType(v string) *ListProjectMvRecommendationsRequest
	GetType() *string
}

type ListProjectMvRecommendationsRequest struct {
	// The start date for the recommendation analysis. The format is yyyyMMdd.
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
	// The filter condition for source tables. Separate multiple table names with commas.
	//
	// example:
	//
	// example_project.default.sales
	TableName *string `json:"tableName,omitempty" xml:"tableName,omitempty"`
	// The end date for the recommendation analysis. The format is yyyyMMdd.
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

func (s ListProjectMvRecommendationsRequest) String() string {
	return dara.Prettify(s)
}

func (s ListProjectMvRecommendationsRequest) GoString() string {
	return s.String()
}

func (s *ListProjectMvRecommendationsRequest) GetFrom() *string {
	return s.From
}

func (s *ListProjectMvRecommendationsRequest) GetOrder() *string {
	return s.Order
}

func (s *ListProjectMvRecommendationsRequest) GetPageNumber() *int64 {
	return s.PageNumber
}

func (s *ListProjectMvRecommendationsRequest) GetPageSize() *int64 {
	return s.PageSize
}

func (s *ListProjectMvRecommendationsRequest) GetSortField() *string {
	return s.SortField
}

func (s *ListProjectMvRecommendationsRequest) GetTableName() *string {
	return s.TableName
}

func (s *ListProjectMvRecommendationsRequest) GetTo() *string {
	return s.To
}

func (s *ListProjectMvRecommendationsRequest) GetType() *string {
	return s.Type
}

func (s *ListProjectMvRecommendationsRequest) SetFrom(v string) *ListProjectMvRecommendationsRequest {
	s.From = &v
	return s
}

func (s *ListProjectMvRecommendationsRequest) SetOrder(v string) *ListProjectMvRecommendationsRequest {
	s.Order = &v
	return s
}

func (s *ListProjectMvRecommendationsRequest) SetPageNumber(v int64) *ListProjectMvRecommendationsRequest {
	s.PageNumber = &v
	return s
}

func (s *ListProjectMvRecommendationsRequest) SetPageSize(v int64) *ListProjectMvRecommendationsRequest {
	s.PageSize = &v
	return s
}

func (s *ListProjectMvRecommendationsRequest) SetSortField(v string) *ListProjectMvRecommendationsRequest {
	s.SortField = &v
	return s
}

func (s *ListProjectMvRecommendationsRequest) SetTableName(v string) *ListProjectMvRecommendationsRequest {
	s.TableName = &v
	return s
}

func (s *ListProjectMvRecommendationsRequest) SetTo(v string) *ListProjectMvRecommendationsRequest {
	s.To = &v
	return s
}

func (s *ListProjectMvRecommendationsRequest) SetType(v string) *ListProjectMvRecommendationsRequest {
	s.Type = &v
	return s
}

func (s *ListProjectMvRecommendationsRequest) Validate() error {
	return dara.Validate(s)
}
