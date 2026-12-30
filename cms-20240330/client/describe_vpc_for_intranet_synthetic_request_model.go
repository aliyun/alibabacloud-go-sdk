// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeVpcForIntranetSyntheticRequest interface {
	dara.Model
	String() string
	GoString() string
	SetMaxResults(v int32) *DescribeVpcForIntranetSyntheticRequest
	GetMaxResults() *int32
	SetNextToken(v string) *DescribeVpcForIntranetSyntheticRequest
	GetNextToken() *string
	SetPageNumber(v int32) *DescribeVpcForIntranetSyntheticRequest
	GetPageNumber() *int32
	SetPageSize(v int32) *DescribeVpcForIntranetSyntheticRequest
	GetPageSize() *int32
	SetQueryAll(v bool) *DescribeVpcForIntranetSyntheticRequest
	GetQueryAll() *bool
	SetRegion(v string) *DescribeVpcForIntranetSyntheticRequest
	GetRegion() *string
	SetVpcId(v string) *DescribeVpcForIntranetSyntheticRequest
	GetVpcId() *string
}

type DescribeVpcForIntranetSyntheticRequest struct {
	// The maximum number of data records to return in this request.
	//
	// example:
	//
	// 10
	MaxResults *int32 `json:"maxResults,omitempty" xml:"maxResults,omitempty"`
	// The optional string query parameter for pagination. The example value demonstrates the string format only and cannot be used directly for pagination. To query VPCs by page, omit this parameter and use pageNumber and pageSize to specify the page number and page size.
	//
	// example:
	//
	// VGhpcy1pcy1hLXNhbXBsZQ==
	NextToken *string `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
	// The page number to query. This parameter takes effect only when queryAll is set to false. Default value: 1.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"pageNumber,omitempty" xml:"pageNumber,omitempty"`
	// The maximum number of VPCs to return per page. This parameter takes effect only when queryAll is set to false. Valid values: 1 to 50. Default value: 10.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"pageSize,omitempty" xml:"pageSize,omitempty"`
	// Specifies whether to merge the query results of all pages. Valid values:
	//
	// - true: Merges the results of all pages.
	//
	// - false: Queries results by page.
	//
	// Default value: false.
	//
	// example:
	//
	// false
	QueryAll *bool `json:"queryAll,omitempty" xml:"queryAll,omitempty"`
	// The ID of the region where the VPCs to query are located.
	//
	// example:
	//
	// cn-hangzhou
	Region *string `json:"region,omitempty" xml:"region,omitempty"`
	// The ID of the virtual private cloud (VPC) to query. This parameter is used to filter results by VPC.
	//
	// example:
	//
	// vpc-bp1k7m3n9p2q4r6s8t0uv
	VpcId *string `json:"vpcId,omitempty" xml:"vpcId,omitempty"`
}

func (s DescribeVpcForIntranetSyntheticRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeVpcForIntranetSyntheticRequest) GoString() string {
	return s.String()
}

func (s *DescribeVpcForIntranetSyntheticRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *DescribeVpcForIntranetSyntheticRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *DescribeVpcForIntranetSyntheticRequest) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *DescribeVpcForIntranetSyntheticRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *DescribeVpcForIntranetSyntheticRequest) GetQueryAll() *bool {
	return s.QueryAll
}

func (s *DescribeVpcForIntranetSyntheticRequest) GetRegion() *string {
	return s.Region
}

func (s *DescribeVpcForIntranetSyntheticRequest) GetVpcId() *string {
	return s.VpcId
}

func (s *DescribeVpcForIntranetSyntheticRequest) SetMaxResults(v int32) *DescribeVpcForIntranetSyntheticRequest {
	s.MaxResults = &v
	return s
}

func (s *DescribeVpcForIntranetSyntheticRequest) SetNextToken(v string) *DescribeVpcForIntranetSyntheticRequest {
	s.NextToken = &v
	return s
}

func (s *DescribeVpcForIntranetSyntheticRequest) SetPageNumber(v int32) *DescribeVpcForIntranetSyntheticRequest {
	s.PageNumber = &v
	return s
}

func (s *DescribeVpcForIntranetSyntheticRequest) SetPageSize(v int32) *DescribeVpcForIntranetSyntheticRequest {
	s.PageSize = &v
	return s
}

func (s *DescribeVpcForIntranetSyntheticRequest) SetQueryAll(v bool) *DescribeVpcForIntranetSyntheticRequest {
	s.QueryAll = &v
	return s
}

func (s *DescribeVpcForIntranetSyntheticRequest) SetRegion(v string) *DescribeVpcForIntranetSyntheticRequest {
	s.Region = &v
	return s
}

func (s *DescribeVpcForIntranetSyntheticRequest) SetVpcId(v string) *DescribeVpcForIntranetSyntheticRequest {
	s.VpcId = &v
	return s
}

func (s *DescribeVpcForIntranetSyntheticRequest) Validate() error {
	return dara.Validate(s)
}
