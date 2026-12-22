// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeInstanceInfoRequest interface {
	dara.Model
	String() string
	GoString() string
	SetInstanceId(v string) *DescribeInstanceInfoRequest
	GetInstanceId() *string
	SetRegionId(v string) *DescribeInstanceInfoRequest
	GetRegionId() *string
	SetResourceGroupId(v string) *DescribeInstanceInfoRequest
	GetResourceGroupId() *string
}

type DescribeInstanceInfoRequest struct {
	// The ID of the WAF instance to query.
	//
	// If you do not specify this parameter, the information about all WAF instances in the Chinese mainland or outside the Chinese mainland is queried.
	//
	// example:
	//
	// waf-cn-tl32ast****
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// The region where the WAF instance resides. Valid values:
	//
	// - **cn-hangzhou**: the Chinese mainland.
	//
	// - **ap-southeast-1**: outside the Chinese mainland.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The ID of the resource group to which the WAF instance belongs in Resource Management. If you do not specify this parameter, the default resource group is used.
	//
	// example:
	//
	// rg-atstuj3rtop****
	ResourceGroupId *string `json:"ResourceGroupId,omitempty" xml:"ResourceGroupId,omitempty"`
}

func (s DescribeInstanceInfoRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeInstanceInfoRequest) GoString() string {
	return s.String()
}

func (s *DescribeInstanceInfoRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *DescribeInstanceInfoRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *DescribeInstanceInfoRequest) GetResourceGroupId() *string {
	return s.ResourceGroupId
}

func (s *DescribeInstanceInfoRequest) SetInstanceId(v string) *DescribeInstanceInfoRequest {
	s.InstanceId = &v
	return s
}

func (s *DescribeInstanceInfoRequest) SetRegionId(v string) *DescribeInstanceInfoRequest {
	s.RegionId = &v
	return s
}

func (s *DescribeInstanceInfoRequest) SetResourceGroupId(v string) *DescribeInstanceInfoRequest {
	s.ResourceGroupId = &v
	return s
}

func (s *DescribeInstanceInfoRequest) Validate() error {
	return dara.Validate(s)
}
