// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeInstanceSpecInfoRequest interface {
	dara.Model
	String() string
	GoString() string
	SetInstanceId(v string) *DescribeInstanceSpecInfoRequest
	GetInstanceId() *string
	SetRegionId(v string) *DescribeInstanceSpecInfoRequest
	GetRegionId() *string
	SetResourceGroupId(v string) *DescribeInstanceSpecInfoRequest
	GetResourceGroupId() *string
}

type DescribeInstanceSpecInfoRequest struct {
	// The ID of the WAF instance to query.
	//
	// > You can call [DescribeInstanceInfo](https://help.aliyun.com/document_detail/140857.html) to query the ID of the current WAF instance.
	//
	// example:
	//
	// waf-cn-st2225l****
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
	// The ID of the resource group to which the WAF instance belongs in Resource Management. This parameter is empty by default, which indicates that the instance belongs to the default resource group.
	//
	// For more information about resource groups, see [Create a resource group](https://help.aliyun.com/document_detail/94485.html).
	//
	// example:
	//
	// rg-atstuj3rtop****
	ResourceGroupId *string `json:"ResourceGroupId,omitempty" xml:"ResourceGroupId,omitempty"`
}

func (s DescribeInstanceSpecInfoRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeInstanceSpecInfoRequest) GoString() string {
	return s.String()
}

func (s *DescribeInstanceSpecInfoRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *DescribeInstanceSpecInfoRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *DescribeInstanceSpecInfoRequest) GetResourceGroupId() *string {
	return s.ResourceGroupId
}

func (s *DescribeInstanceSpecInfoRequest) SetInstanceId(v string) *DescribeInstanceSpecInfoRequest {
	s.InstanceId = &v
	return s
}

func (s *DescribeInstanceSpecInfoRequest) SetRegionId(v string) *DescribeInstanceSpecInfoRequest {
	s.RegionId = &v
	return s
}

func (s *DescribeInstanceSpecInfoRequest) SetResourceGroupId(v string) *DescribeInstanceSpecInfoRequest {
	s.ResourceGroupId = &v
	return s
}

func (s *DescribeInstanceSpecInfoRequest) Validate() error {
	return dara.Validate(s)
}
