// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeEventsForRegionRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClusterId(v string) *DescribeEventsForRegionRequest
	GetClusterId() *string
	SetMaxResults(v int32) *DescribeEventsForRegionRequest
	GetMaxResults() *int32
	SetNextToken(v string) *DescribeEventsForRegionRequest
	GetNextToken() *string
	SetPageNumber(v int64) *DescribeEventsForRegionRequest
	GetPageNumber() *int64
	SetPageSize(v int64) *DescribeEventsForRegionRequest
	GetPageSize() *int64
}

type DescribeEventsForRegionRequest struct {
	// The cluster ID.
	//
	// example:
	//
	// cf62854ac2130470897be7a27ed1f****
	ClusterId *string `json:"cluster_id,omitempty" xml:"cluster_id,omitempty"`
	// The maximum number of results to return for a single request.
	//
	// example:
	//
	// 50
	MaxResults *int32 `json:"max_results,omitempty" xml:"max_results,omitempty"`
	// The pagination token. Set the value to the next_token value returned from the previous API call.
	//
	// example:
	//
	// 0123456789ab4cde8f0123456789abcd
	NextToken *string `json:"next_token,omitempty" xml:"next_token,omitempty"`
	// The page number.
	//
	// example:
	//
	// 1
	PageNumber *int64 `json:"page_number,omitempty" xml:"page_number,omitempty"`
	// The maximum number of results to display on each page.
	//
	// Valid values: 1 to 100.
	//
	// Default value: 50.
	//
	// example:
	//
	// 50
	PageSize *int64 `json:"page_size,omitempty" xml:"page_size,omitempty"`
}

func (s DescribeEventsForRegionRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeEventsForRegionRequest) GoString() string {
	return s.String()
}

func (s *DescribeEventsForRegionRequest) GetClusterId() *string {
	return s.ClusterId
}

func (s *DescribeEventsForRegionRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *DescribeEventsForRegionRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *DescribeEventsForRegionRequest) GetPageNumber() *int64 {
	return s.PageNumber
}

func (s *DescribeEventsForRegionRequest) GetPageSize() *int64 {
	return s.PageSize
}

func (s *DescribeEventsForRegionRequest) SetClusterId(v string) *DescribeEventsForRegionRequest {
	s.ClusterId = &v
	return s
}

func (s *DescribeEventsForRegionRequest) SetMaxResults(v int32) *DescribeEventsForRegionRequest {
	s.MaxResults = &v
	return s
}

func (s *DescribeEventsForRegionRequest) SetNextToken(v string) *DescribeEventsForRegionRequest {
	s.NextToken = &v
	return s
}

func (s *DescribeEventsForRegionRequest) SetPageNumber(v int64) *DescribeEventsForRegionRequest {
	s.PageNumber = &v
	return s
}

func (s *DescribeEventsForRegionRequest) SetPageSize(v int64) *DescribeEventsForRegionRequest {
	s.PageSize = &v
	return s
}

func (s *DescribeEventsForRegionRequest) Validate() error {
	return dara.Validate(s)
}
