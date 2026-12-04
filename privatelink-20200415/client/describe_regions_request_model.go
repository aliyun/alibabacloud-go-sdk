// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeRegionsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetRegionId(v string) *DescribeRegionsRequest
	GetRegionId() *string
	SetServiceResourceType(v string) *DescribeRegionsRequest
	GetServiceResourceType() *string
}

type DescribeRegionsRequest struct {
	// The region ID.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The EPS resource type. The regions supported by PrivateLink vary based on the EPS resource type. You can specify an EPS resource type when you query the regions supported by PrivateLink. Valid values:
	//
	// - **slb*	- (default): Classic Load Balancer (CLB) for load balancing.
	//
	// - **alb**: Application Load Balancer (ALB) for load balancing.
	//
	// - **nlb**: Network Load Balancer (NLB) for load balancing.
	//
	// - **gwlb**: Gateway Load Balancer (GWLB) for load balancing.
	//
	// - **ALL**: All the preceding EPS resource types.
	//
	// example:
	//
	// slb
	ServiceResourceType *string `json:"ServiceResourceType,omitempty" xml:"ServiceResourceType,omitempty"`
}

func (s DescribeRegionsRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeRegionsRequest) GoString() string {
	return s.String()
}

func (s *DescribeRegionsRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *DescribeRegionsRequest) GetServiceResourceType() *string {
	return s.ServiceResourceType
}

func (s *DescribeRegionsRequest) SetRegionId(v string) *DescribeRegionsRequest {
	s.RegionId = &v
	return s
}

func (s *DescribeRegionsRequest) SetServiceResourceType(v string) *DescribeRegionsRequest {
	s.ServiceResourceType = &v
	return s
}

func (s *DescribeRegionsRequest) Validate() error {
	return dara.Validate(s)
}
