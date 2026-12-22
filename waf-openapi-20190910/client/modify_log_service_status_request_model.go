// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyLogServiceStatusRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDomain(v string) *ModifyLogServiceStatusRequest
	GetDomain() *string
	SetEnabled(v int32) *ModifyLogServiceStatusRequest
	GetEnabled() *int32
	SetInstanceId(v string) *ModifyLogServiceStatusRequest
	GetInstanceId() *string
	SetRegionId(v string) *ModifyLogServiceStatusRequest
	GetRegionId() *string
	SetResourceGroupId(v string) *ModifyLogServiceStatusRequest
	GetResourceGroupId() *string
}

type ModifyLogServiceStatusRequest struct {
	// The name of the added domain name.
	//
	// This parameter is required.
	//
	// example:
	//
	// www.example.com
	Domain *string `json:"Domain,omitempty" xml:"Domain,omitempty"`
	// Specifies whether to enable the log collection feature. Valid values:
	//
	// - **0**: Disables the feature.
	//
	// - **1**: Enables the feature.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1
	Enabled *int32 `json:"Enabled,omitempty" xml:"Enabled,omitempty"`
	// Instance ID of the WAF instance.
	//
	// You can call the [DescribeInstanceInfo](https://help.aliyun.com/document_detail/140857.html) operation to query instance ID of the WAF instance.
	//
	// This parameter is required.
	//
	// example:
	//
	// waf_elasticity-cn-0xldbqt****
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
	// The ID of the resource group to which the WAF instance belongs in Resource Management. This parameter is empty by default, which indicates the default resource group.
	//
	// For more information about resource groups, see [Create a resource group](https://help.aliyun.com/document_detail/94485.html).
	//
	// example:
	//
	// rg-atstuj3rtop****
	ResourceGroupId *string `json:"ResourceGroupId,omitempty" xml:"ResourceGroupId,omitempty"`
}

func (s ModifyLogServiceStatusRequest) String() string {
	return dara.Prettify(s)
}

func (s ModifyLogServiceStatusRequest) GoString() string {
	return s.String()
}

func (s *ModifyLogServiceStatusRequest) GetDomain() *string {
	return s.Domain
}

func (s *ModifyLogServiceStatusRequest) GetEnabled() *int32 {
	return s.Enabled
}

func (s *ModifyLogServiceStatusRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *ModifyLogServiceStatusRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *ModifyLogServiceStatusRequest) GetResourceGroupId() *string {
	return s.ResourceGroupId
}

func (s *ModifyLogServiceStatusRequest) SetDomain(v string) *ModifyLogServiceStatusRequest {
	s.Domain = &v
	return s
}

func (s *ModifyLogServiceStatusRequest) SetEnabled(v int32) *ModifyLogServiceStatusRequest {
	s.Enabled = &v
	return s
}

func (s *ModifyLogServiceStatusRequest) SetInstanceId(v string) *ModifyLogServiceStatusRequest {
	s.InstanceId = &v
	return s
}

func (s *ModifyLogServiceStatusRequest) SetRegionId(v string) *ModifyLogServiceStatusRequest {
	s.RegionId = &v
	return s
}

func (s *ModifyLogServiceStatusRequest) SetResourceGroupId(v string) *ModifyLogServiceStatusRequest {
	s.ResourceGroupId = &v
	return s
}

func (s *ModifyLogServiceStatusRequest) Validate() error {
	return dara.Validate(s)
}
