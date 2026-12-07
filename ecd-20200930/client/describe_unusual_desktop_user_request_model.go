// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeUnusualDesktopUserRequest interface {
	dara.Model
	String() string
	GoString() string
	SetMaxResults(v int32) *DescribeUnusualDesktopUserRequest
	GetMaxResults() *int32
	SetNextToken(v string) *DescribeUnusualDesktopUserRequest
	GetNextToken() *string
	SetRegionId(v string) *DescribeUnusualDesktopUserRequest
	GetRegionId() *string
	SetResourceType(v string) *DescribeUnusualDesktopUserRequest
	GetResourceType() *string
}

type DescribeUnusualDesktopUserRequest struct {
	// The number of entries to return per page during paging in a paged query.
	//
	// - Maximum value: 10.
	//
	// - Default value: 10.
	//
	// example:
	//
	// 5
	MaxResults *int32 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// The token used to start the next query. If this parameter is empty, no more results are available.
	//
	// example:
	//
	// caeba0bbb2be03f84eb48b699f0a4883
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
	// The region ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-shanghai
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The resource type. Valid values:
	//
	// - desktop: cloud desktop.
	//
	// - desktopGroup: cloud desktop pool.
	//
	// Default value: empty. If this parameter is left empty, only the total number of all resources is returned.
	//
	// example:
	//
	// desktop
	ResourceType *string `json:"ResourceType,omitempty" xml:"ResourceType,omitempty"`
}

func (s DescribeUnusualDesktopUserRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeUnusualDesktopUserRequest) GoString() string {
	return s.String()
}

func (s *DescribeUnusualDesktopUserRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *DescribeUnusualDesktopUserRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *DescribeUnusualDesktopUserRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *DescribeUnusualDesktopUserRequest) GetResourceType() *string {
	return s.ResourceType
}

func (s *DescribeUnusualDesktopUserRequest) SetMaxResults(v int32) *DescribeUnusualDesktopUserRequest {
	s.MaxResults = &v
	return s
}

func (s *DescribeUnusualDesktopUserRequest) SetNextToken(v string) *DescribeUnusualDesktopUserRequest {
	s.NextToken = &v
	return s
}

func (s *DescribeUnusualDesktopUserRequest) SetRegionId(v string) *DescribeUnusualDesktopUserRequest {
	s.RegionId = &v
	return s
}

func (s *DescribeUnusualDesktopUserRequest) SetResourceType(v string) *DescribeUnusualDesktopUserRequest {
	s.ResourceType = &v
	return s
}

func (s *DescribeUnusualDesktopUserRequest) Validate() error {
	return dara.Validate(s)
}
