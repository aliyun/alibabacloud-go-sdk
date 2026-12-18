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
	// Filters dashboards by substring match on the display title (or the URL name if no title is set). The length cannot exceed 128 characters.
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
	// Filters dashboards by exact match on the URL name. The length cannot exceed 128 characters.
	//
	// example:
	//
	// revenue-dashboard
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The NextToken (opaque pagination token) returned from the previous page, used to retrieve the next page of data. Do not pass this parameter when querying the first page.
	//
	// example:
	//
	// eyJrIjoiZGFzaGJvYXJkcyJ9.0123456789abcdef012345
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
	// The field to sort by. Valid values: UPDATED_AT (sort by last modified time, default) and CREATED_AT (sort by creation time).
	//
	// example:
	//
	// UPDATED_AT
	SortBy *string `json:"SortBy,omitempty" xml:"SortBy,omitempty"`
	// The sort order. Valid values: DESC (descending order, default) and ASC (ascending order).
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
