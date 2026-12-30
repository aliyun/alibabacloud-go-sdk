// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeLogAutoScalePolicyRequest interface {
	dara.Model
	String() string
	GoString() string
	SetInstanceId(v string) *DescribeLogAutoScalePolicyRequest
	GetInstanceId() *string
	SetRegionId(v string) *DescribeLogAutoScalePolicyRequest
	GetRegionId() *string
	SetResourceManagerResourceGroupId(v string) *DescribeLogAutoScalePolicyRequest
	GetResourceManagerResourceGroupId() *string
}

type DescribeLogAutoScalePolicyRequest struct {
	// The ID of the WAF instance.
	//
	// > You can call the [DescribeInstance](https://help.aliyun.com/document_detail/433756.html) operation to query the ID of the WAF instance.
	//
	// This parameter is required.
	//
	// example:
	//
	// waf-cn-7pp26f1****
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
	// The ID of the Alibaba Cloud resource group.
	//
	// example:
	//
	// rg-dfsd****
	ResourceManagerResourceGroupId *string `json:"ResourceManagerResourceGroupId,omitempty" xml:"ResourceManagerResourceGroupId,omitempty"`
}

func (s DescribeLogAutoScalePolicyRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeLogAutoScalePolicyRequest) GoString() string {
	return s.String()
}

func (s *DescribeLogAutoScalePolicyRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *DescribeLogAutoScalePolicyRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *DescribeLogAutoScalePolicyRequest) GetResourceManagerResourceGroupId() *string {
	return s.ResourceManagerResourceGroupId
}

func (s *DescribeLogAutoScalePolicyRequest) SetInstanceId(v string) *DescribeLogAutoScalePolicyRequest {
	s.InstanceId = &v
	return s
}

func (s *DescribeLogAutoScalePolicyRequest) SetRegionId(v string) *DescribeLogAutoScalePolicyRequest {
	s.RegionId = &v
	return s
}

func (s *DescribeLogAutoScalePolicyRequest) SetResourceManagerResourceGroupId(v string) *DescribeLogAutoScalePolicyRequest {
	s.ResourceManagerResourceGroupId = &v
	return s
}

func (s *DescribeLogAutoScalePolicyRequest) Validate() error {
	return dara.Validate(s)
}
