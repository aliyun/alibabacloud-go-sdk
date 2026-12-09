// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeFlussInstancesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetInstanceId(v string) *DescribeFlussInstancesRequest
	GetInstanceId() *string
	SetMaxResults(v int32) *DescribeFlussInstancesRequest
	GetMaxResults() *int32
	SetNextToken(v string) *DescribeFlussInstancesRequest
	GetNextToken() *string
	SetPageIndex(v int32) *DescribeFlussInstancesRequest
	GetPageIndex() *int32
	SetPageSize(v int32) *DescribeFlussInstancesRequest
	GetPageSize() *int32
	SetRegion(v string) *DescribeFlussInstancesRequest
	GetRegion() *string
}

type DescribeFlussInstancesRequest struct {
	// The Fluss instance ID used to filter results.
	//
	// example:
	//
	// fluss-cn-xxx
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// The maximum number of instances to return in this query.
	//
	// example:
	//
	// 10
	MaxResults *int32 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// The token used to continue the paging query. This parameter is not currently supported.
	//
	// example:
	//
	// placeholder
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
	// The page number to query. Pages start from 1.
	//
	// example:
	//
	// 1
	PageIndex *int32 `json:"PageIndex,omitempty" xml:"PageIndex,omitempty"`
	// The maximum number of data records to read in this request.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The region ID of the Fluss instances to query.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-beijing
	Region *string `json:"Region,omitempty" xml:"Region,omitempty"`
}

func (s DescribeFlussInstancesRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeFlussInstancesRequest) GoString() string {
	return s.String()
}

func (s *DescribeFlussInstancesRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *DescribeFlussInstancesRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *DescribeFlussInstancesRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *DescribeFlussInstancesRequest) GetPageIndex() *int32 {
	return s.PageIndex
}

func (s *DescribeFlussInstancesRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *DescribeFlussInstancesRequest) GetRegion() *string {
	return s.Region
}

func (s *DescribeFlussInstancesRequest) SetInstanceId(v string) *DescribeFlussInstancesRequest {
	s.InstanceId = &v
	return s
}

func (s *DescribeFlussInstancesRequest) SetMaxResults(v int32) *DescribeFlussInstancesRequest {
	s.MaxResults = &v
	return s
}

func (s *DescribeFlussInstancesRequest) SetNextToken(v string) *DescribeFlussInstancesRequest {
	s.NextToken = &v
	return s
}

func (s *DescribeFlussInstancesRequest) SetPageIndex(v int32) *DescribeFlussInstancesRequest {
	s.PageIndex = &v
	return s
}

func (s *DescribeFlussInstancesRequest) SetPageSize(v int32) *DescribeFlussInstancesRequest {
	s.PageSize = &v
	return s
}

func (s *DescribeFlussInstancesRequest) SetRegion(v string) *DescribeFlussInstancesRequest {
	s.Region = &v
	return s
}

func (s *DescribeFlussInstancesRequest) Validate() error {
	return dara.Validate(s)
}
