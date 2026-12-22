// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeWafSourceIpSegmentRequest interface {
	dara.Model
	String() string
	GoString() string
	SetInstanceId(v string) *DescribeWafSourceIpSegmentRequest
	GetInstanceId() *string
	SetRegionId(v string) *DescribeWafSourceIpSegmentRequest
	GetRegionId() *string
	SetResourceGroupId(v string) *DescribeWafSourceIpSegmentRequest
	GetResourceGroupId() *string
}

type DescribeWafSourceIpSegmentRequest struct {
	// The ID of the WAF instance that you want to query.
	//
	// > You can call the [DescribeInstanceInfo](https://help.aliyun.com/document_detail/140857.html) operation to query the ID of the WAF instance.
	//
	// This parameter is required.
	//
	// example:
	//
	// waf-cn-zz11sr5****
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
	// The ID of the resource group to which the WAF instance belongs in Resource Management. If this parameter is left empty, the instance belongs to the default resource group.
	//
	// For more information about resource groups, see [Create a resource group](https://help.aliyun.com/document_detail/94485.html).
	//
	// example:
	//
	// rg-acfm2pz25js****
	ResourceGroupId *string `json:"ResourceGroupId,omitempty" xml:"ResourceGroupId,omitempty"`
}

func (s DescribeWafSourceIpSegmentRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeWafSourceIpSegmentRequest) GoString() string {
	return s.String()
}

func (s *DescribeWafSourceIpSegmentRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *DescribeWafSourceIpSegmentRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *DescribeWafSourceIpSegmentRequest) GetResourceGroupId() *string {
	return s.ResourceGroupId
}

func (s *DescribeWafSourceIpSegmentRequest) SetInstanceId(v string) *DescribeWafSourceIpSegmentRequest {
	s.InstanceId = &v
	return s
}

func (s *DescribeWafSourceIpSegmentRequest) SetRegionId(v string) *DescribeWafSourceIpSegmentRequest {
	s.RegionId = &v
	return s
}

func (s *DescribeWafSourceIpSegmentRequest) SetResourceGroupId(v string) *DescribeWafSourceIpSegmentRequest {
	s.ResourceGroupId = &v
	return s
}

func (s *DescribeWafSourceIpSegmentRequest) Validate() error {
	return dara.Validate(s)
}
