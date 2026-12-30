// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyLogAutoScalePolicyRequest interface {
	dara.Model
	String() string
	GoString() string
	SetExpandEnabled(v bool) *ModifyLogAutoScalePolicyRequest
	GetExpandEnabled() *bool
	SetExpandMaxCapacityTB(v float64) *ModifyLogAutoScalePolicyRequest
	GetExpandMaxCapacityTB() *float64
	SetExpandStepTB(v float64) *ModifyLogAutoScalePolicyRequest
	GetExpandStepTB() *float64
	SetExpandThresholdPercent(v int32) *ModifyLogAutoScalePolicyRequest
	GetExpandThresholdPercent() *int32
	SetInstanceId(v string) *ModifyLogAutoScalePolicyRequest
	GetInstanceId() *string
	SetRegionId(v string) *ModifyLogAutoScalePolicyRequest
	GetRegionId() *string
	SetResourceManagerResourceGroupId(v string) *ModifyLogAutoScalePolicyRequest
	GetResourceManagerResourceGroupId() *string
}

type ModifyLogAutoScalePolicyRequest struct {
	// Specifies whether to enable automatic scaling for log storage capacity. Valid values:
	//
	// - **true**: enables automatic scaling.
	//
	// - **false**: disables automatic scaling.
	//
	// This parameter is required.
	//
	// example:
	//
	// true
	ExpandEnabled *bool `json:"ExpandEnabled,omitempty" xml:"ExpandEnabled,omitempty"`
	// The maximum log storage capacity for automatic scaling. Unit: TB. Valid values: 0.1 to 500. The value can be rounded to one decimal place. This parameter is required when **ExpandEnabled*	- is set to **true**.
	//
	// > Automatic scaling stops when the capacity of the Logstore reaches or exceeds the specified upper limit.
	//
	// example:
	//
	// 30
	ExpandMaxCapacityTB *float64 `json:"ExpandMaxCapacityTB,omitempty" xml:"ExpandMaxCapacityTB,omitempty"`
	// The log storage capacity increment for each scaling event. Unit: TB. Valid values: 0.1 to 10. The value can be rounded to one decimal place. This parameter is required when **ExpandEnabled*	- is set to **true**.
	//
	// example:
	//
	// 0.1
	ExpandStepTB *float64 `json:"ExpandStepTB,omitempty" xml:"ExpandStepTB,omitempty"`
	// The log usage threshold that triggers automatic scaling. Unit: percentage. Valid values: 50 to 95. This parameter is required when **ExpandEnabled*	- is set to **true**.
	//
	// example:
	//
	// 70
	ExpandThresholdPercent *int32 `json:"ExpandThresholdPercent,omitempty" xml:"ExpandThresholdPercent,omitempty"`
	// Instance ID of the WAF instance.
	//
	// > You can call the [DescribeInstance](https://help.aliyun.com/document_detail/433756.html) operation to query instance ID of the WAF instance.
	//
	// This parameter is required.
	//
	// example:
	//
	// waf_v3prepaid_public_cn-***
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
	// rg-dyrdyz****
	ResourceManagerResourceGroupId *string `json:"ResourceManagerResourceGroupId,omitempty" xml:"ResourceManagerResourceGroupId,omitempty"`
}

func (s ModifyLogAutoScalePolicyRequest) String() string {
	return dara.Prettify(s)
}

func (s ModifyLogAutoScalePolicyRequest) GoString() string {
	return s.String()
}

func (s *ModifyLogAutoScalePolicyRequest) GetExpandEnabled() *bool {
	return s.ExpandEnabled
}

func (s *ModifyLogAutoScalePolicyRequest) GetExpandMaxCapacityTB() *float64 {
	return s.ExpandMaxCapacityTB
}

func (s *ModifyLogAutoScalePolicyRequest) GetExpandStepTB() *float64 {
	return s.ExpandStepTB
}

func (s *ModifyLogAutoScalePolicyRequest) GetExpandThresholdPercent() *int32 {
	return s.ExpandThresholdPercent
}

func (s *ModifyLogAutoScalePolicyRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *ModifyLogAutoScalePolicyRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *ModifyLogAutoScalePolicyRequest) GetResourceManagerResourceGroupId() *string {
	return s.ResourceManagerResourceGroupId
}

func (s *ModifyLogAutoScalePolicyRequest) SetExpandEnabled(v bool) *ModifyLogAutoScalePolicyRequest {
	s.ExpandEnabled = &v
	return s
}

func (s *ModifyLogAutoScalePolicyRequest) SetExpandMaxCapacityTB(v float64) *ModifyLogAutoScalePolicyRequest {
	s.ExpandMaxCapacityTB = &v
	return s
}

func (s *ModifyLogAutoScalePolicyRequest) SetExpandStepTB(v float64) *ModifyLogAutoScalePolicyRequest {
	s.ExpandStepTB = &v
	return s
}

func (s *ModifyLogAutoScalePolicyRequest) SetExpandThresholdPercent(v int32) *ModifyLogAutoScalePolicyRequest {
	s.ExpandThresholdPercent = &v
	return s
}

func (s *ModifyLogAutoScalePolicyRequest) SetInstanceId(v string) *ModifyLogAutoScalePolicyRequest {
	s.InstanceId = &v
	return s
}

func (s *ModifyLogAutoScalePolicyRequest) SetRegionId(v string) *ModifyLogAutoScalePolicyRequest {
	s.RegionId = &v
	return s
}

func (s *ModifyLogAutoScalePolicyRequest) SetResourceManagerResourceGroupId(v string) *ModifyLogAutoScalePolicyRequest {
	s.ResourceManagerResourceGroupId = &v
	return s
}

func (s *ModifyLogAutoScalePolicyRequest) Validate() error {
	return dara.Validate(s)
}
