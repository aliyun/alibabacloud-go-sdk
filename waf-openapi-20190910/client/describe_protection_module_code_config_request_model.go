// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeProtectionModuleCodeConfigRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCodeType(v int32) *DescribeProtectionModuleCodeConfigRequest
	GetCodeType() *int32
	SetCodeValue(v int32) *DescribeProtectionModuleCodeConfigRequest
	GetCodeValue() *int32
	SetInstanceId(v string) *DescribeProtectionModuleCodeConfigRequest
	GetInstanceId() *string
	SetRegionId(v string) *DescribeProtectionModuleCodeConfigRequest
	GetRegionId() *string
	SetResourceGroupId(v string) *DescribeProtectionModuleCodeConfigRequest
	GetResourceGroupId() *string
}

type DescribeProtectionModuleCodeConfigRequest struct {
	// The type of code to query. Set the value to **14**, which indicates region codes applicable to the region-level IP blacklist configuration of WAF.
	//
	// This parameter is required.
	//
	// example:
	//
	// 14
	CodeType *int32 `json:"CodeType,omitempty" xml:"CodeType,omitempty"`
	// The type of region code to query. Valid values:
	//
	// - **0**: queries region codes for regions inside the Chinese mainland.
	//
	// - **1**: queries region codes for regions outside the Chinese mainland.
	//
	// If you do not specify this parameter, region codes of all types are queried.
	//
	// example:
	//
	// 0
	CodeValue *int32 `json:"CodeValue,omitempty" xml:"CodeValue,omitempty"`
	// The ID of the WAF instance.
	//
	// > You can call the [DescribeInstanceInfo](https://help.aliyun.com/document_detail/140857.html) operation to query the ID of the WAF instance.
	//
	// This parameter is required.
	//
	// example:
	//
	// waf-cn-tl32ast****
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// The region where the WAF instance resides. Valid values: cn-hangzhou for the Chinese mainland, and ap-southeast-1 for regions outside the Chinese mainland.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The ID of the resource group to which the website domain name belongs in Resource Management. If you do not specify this parameter, the default resource group is used.
	//
	// example:
	//
	// rg-acfm2pz25js****
	ResourceGroupId *string `json:"ResourceGroupId,omitempty" xml:"ResourceGroupId,omitempty"`
}

func (s DescribeProtectionModuleCodeConfigRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeProtectionModuleCodeConfigRequest) GoString() string {
	return s.String()
}

func (s *DescribeProtectionModuleCodeConfigRequest) GetCodeType() *int32 {
	return s.CodeType
}

func (s *DescribeProtectionModuleCodeConfigRequest) GetCodeValue() *int32 {
	return s.CodeValue
}

func (s *DescribeProtectionModuleCodeConfigRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *DescribeProtectionModuleCodeConfigRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *DescribeProtectionModuleCodeConfigRequest) GetResourceGroupId() *string {
	return s.ResourceGroupId
}

func (s *DescribeProtectionModuleCodeConfigRequest) SetCodeType(v int32) *DescribeProtectionModuleCodeConfigRequest {
	s.CodeType = &v
	return s
}

func (s *DescribeProtectionModuleCodeConfigRequest) SetCodeValue(v int32) *DescribeProtectionModuleCodeConfigRequest {
	s.CodeValue = &v
	return s
}

func (s *DescribeProtectionModuleCodeConfigRequest) SetInstanceId(v string) *DescribeProtectionModuleCodeConfigRequest {
	s.InstanceId = &v
	return s
}

func (s *DescribeProtectionModuleCodeConfigRequest) SetRegionId(v string) *DescribeProtectionModuleCodeConfigRequest {
	s.RegionId = &v
	return s
}

func (s *DescribeProtectionModuleCodeConfigRequest) SetResourceGroupId(v string) *DescribeProtectionModuleCodeConfigRequest {
	s.ResourceGroupId = &v
	return s
}

func (s *DescribeProtectionModuleCodeConfigRequest) Validate() error {
	return dara.Validate(s)
}
