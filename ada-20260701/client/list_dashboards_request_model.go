// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListDashboardsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetKeyword(v string) *ListDashboardsRequest
	GetKeyword() *string
	SetMaxResults(v int32) *ListDashboardsRequest
	GetMaxResults() *int32
	SetName(v string) *ListDashboardsRequest
	GetName() *string
	SetNextToken(v string) *ListDashboardsRequest
	GetNextToken() *string
	SetSortBy(v string) *ListDashboardsRequest
	GetSortBy() *string
	SetSortOrder(v string) *ListDashboardsRequest
	GetSortOrder() *string
}

type ListDashboardsRequest struct {
	// Filters dashboards by substring match on the display title. If no title is set, the URL name is used. The keyword can be up to 128 characters in length.
	//
	// example:
	//
	// Revenue
	Keyword *string `json:"Keyword,omitempty" xml:"Keyword,omitempty"`
	// The maximum number of dashboards to return per page. Valid values: 1 to 100. Default value: 20.
	//
	// example:
	//
	// 20
	MaxResults *int32 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// Filters dashboards by exact URL name. The name can be up to 128 characters in length.
	//
	// example:
	//
	// revenue-dashboard
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The NextToken returned from the previous page. This opaque pagination token is used to retrieve the next page of data. Do not specify this parameter for the first query.
	//
	// example:
	//
	// eyJrIjoiZGFzaGJvYXJkcyJ9.0123456789abcdef012345
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
	// The field by which to sort the results. Valid values:
	//
	// - UPDATED_AT: Sort by last modified time. This is the default value.
	//
	// - CREATED_AT: Sort by creation time.
	//
	// example:
	//
	// UPDATED_AT
	SortBy *string `json:"SortBy,omitempty" xml:"SortBy,omitempty"`
	// The sort order. Valid values:
	//
	// - DESC: Descending order. This is the default value.
	//
	// - ASC: Ascending order.
	//
	// example:
	//
	// DESC
	SortOrder *string `json:"SortOrder,omitempty" xml:"SortOrder,omitempty"`
}

func (s ListDashboardsRequest) String() string {
	return dara.Prettify(s)
}

func (s ListDashboardsRequest) GoString() string {
	return s.String()
}

func (s *ListDashboardsRequest) GetKeyword() *string {
	return s.Keyword
}

func (s *ListDashboardsRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListDashboardsRequest) GetName() *string {
	return s.Name
}

func (s *ListDashboardsRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *ListDashboardsRequest) GetSortBy() *string {
	return s.SortBy
}

func (s *ListDashboardsRequest) GetSortOrder() *string {
	return s.SortOrder
}

func (s *ListDashboardsRequest) SetKeyword(v string) *ListDashboardsRequest {
	s.Keyword = &v
	return s
}

func (s *ListDashboardsRequest) SetMaxResults(v int32) *ListDashboardsRequest {
	s.MaxResults = &v
	return s
}

func (s *ListDashboardsRequest) SetName(v string) *ListDashboardsRequest {
	s.Name = &v
	return s
}

func (s *ListDashboardsRequest) SetNextToken(v string) *ListDashboardsRequest {
	s.NextToken = &v
	return s
}

func (s *ListDashboardsRequest) SetSortBy(v string) *ListDashboardsRequest {
	s.SortBy = &v
	return s
}

func (s *ListDashboardsRequest) SetSortOrder(v string) *ListDashboardsRequest {
	s.SortOrder = &v
	return s
}

func (s *ListDashboardsRequest) Validate() error {
	return dara.Validate(s)
}
