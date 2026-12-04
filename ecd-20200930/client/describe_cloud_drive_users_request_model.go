// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeCloudDriveUsersRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCdsId(v string) *DescribeCloudDriveUsersRequest
	GetCdsId() *string
	SetEndUserId(v string) *DescribeCloudDriveUsersRequest
	GetEndUserId() *string
	SetMaxResults(v int32) *DescribeCloudDriveUsersRequest
	GetMaxResults() *int32
	SetNextToken(v string) *DescribeCloudDriveUsersRequest
	GetNextToken() *string
	SetRegionId(v string) *DescribeCloudDriveUsersRequest
	GetRegionId() *string
}

type DescribeCloudDriveUsersRequest struct {
	// The enterprise drive ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-hangzhou+cds-066224****
	CdsId *string `json:"CdsId,omitempty" xml:"CdsId,omitempty"`
	// The end user ID. If you specify this parameter, only the personal drive of the specified user is queried. If you leave this parameter empty, the personal drives of all users are queried.
	//
	// example:
	//
	// alice
	EndUserId *string `json:"EndUserId,omitempty" xml:"EndUserId,omitempty"`
	// The number of entries to return per page in a paged query. This parameter is used for paging.
	//
	// - Maximum value: 100.
	//
	// - Default value: 10.
	//
	// example:
	//
	// 10
	MaxResults *int32 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// The pagination token. Set the value to the NextToken value returned from the previous call. You do not need to specify this parameter for the first call.
	//
	// example:
	//
	// aGN4YzAxQGNuLWhhbmd6aG91LjExNzU5NTMyNjgzMTQ1****
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
	// The region ID. You can call the [DescribeRegions](https://help.aliyun.com/document_detail/196646.html) operation to query the list of regions supported by Elastic Desktop Service.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
}

func (s DescribeCloudDriveUsersRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeCloudDriveUsersRequest) GoString() string {
	return s.String()
}

func (s *DescribeCloudDriveUsersRequest) GetCdsId() *string {
	return s.CdsId
}

func (s *DescribeCloudDriveUsersRequest) GetEndUserId() *string {
	return s.EndUserId
}

func (s *DescribeCloudDriveUsersRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *DescribeCloudDriveUsersRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *DescribeCloudDriveUsersRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *DescribeCloudDriveUsersRequest) SetCdsId(v string) *DescribeCloudDriveUsersRequest {
	s.CdsId = &v
	return s
}

func (s *DescribeCloudDriveUsersRequest) SetEndUserId(v string) *DescribeCloudDriveUsersRequest {
	s.EndUserId = &v
	return s
}

func (s *DescribeCloudDriveUsersRequest) SetMaxResults(v int32) *DescribeCloudDriveUsersRequest {
	s.MaxResults = &v
	return s
}

func (s *DescribeCloudDriveUsersRequest) SetNextToken(v string) *DescribeCloudDriveUsersRequest {
	s.NextToken = &v
	return s
}

func (s *DescribeCloudDriveUsersRequest) SetRegionId(v string) *DescribeCloudDriveUsersRequest {
	s.RegionId = &v
	return s
}

func (s *DescribeCloudDriveUsersRequest) Validate() error {
	return dara.Validate(s)
}
