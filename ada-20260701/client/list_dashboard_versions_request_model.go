// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListDashboardVersionsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDashboardId(v string) *ListDashboardVersionsRequest
	GetDashboardId() *string
	SetMaxResults(v int32) *ListDashboardVersionsRequest
	GetMaxResults() *int32
	SetNextToken(v string) *ListDashboardVersionsRequest
	GetNextToken() *string
}

type ListDashboardVersionsRequest struct {
	// The unique identifier of the target dashboard.
	//
	// This parameter is required.
	//
	// example:
	//
	// dash_0123456789abcdef0123456789abcdef
	DashboardId *string `json:"DashboardId,omitempty" xml:"DashboardId,omitempty"`
	// The maximum number of versions to return per page. Valid values: 1 to 100. Default value: 20.
	//
	// example:
	//
	// 20
	MaxResults *int32 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// The pagination token returned from the previous page. This opaque token is used to retrieve earlier versions. Do not specify this parameter when querying the first page.
	//
	// example:
	//
	// eyJrIjoidmVyc2lvbnMifQ.0123456789abcdef012345
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
}

func (s ListDashboardVersionsRequest) String() string {
	return dara.Prettify(s)
}

func (s ListDashboardVersionsRequest) GoString() string {
	return s.String()
}

func (s *ListDashboardVersionsRequest) GetDashboardId() *string {
	return s.DashboardId
}

func (s *ListDashboardVersionsRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListDashboardVersionsRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *ListDashboardVersionsRequest) SetDashboardId(v string) *ListDashboardVersionsRequest {
	s.DashboardId = &v
	return s
}

func (s *ListDashboardVersionsRequest) SetMaxResults(v int32) *ListDashboardVersionsRequest {
	s.MaxResults = &v
	return s
}

func (s *ListDashboardVersionsRequest) SetNextToken(v string) *ListDashboardVersionsRequest {
	s.NextToken = &v
	return s
}

func (s *ListDashboardVersionsRequest) Validate() error {
	return dara.Validate(s)
}
