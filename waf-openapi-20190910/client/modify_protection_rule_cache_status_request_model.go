// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyProtectionRuleCacheStatusRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDefenseType(v string) *ModifyProtectionRuleCacheStatusRequest
	GetDefenseType() *string
	SetDomain(v string) *ModifyProtectionRuleCacheStatusRequest
	GetDomain() *string
	SetInstanceId(v string) *ModifyProtectionRuleCacheStatusRequest
	GetInstanceId() *string
	SetRegionId(v string) *ModifyProtectionRuleCacheStatusRequest
	GetRegionId() *string
	SetResourceGroupId(v string) *ModifyProtectionRuleCacheStatusRequest
	GetResourceGroupId() *string
	SetRuleId(v int64) *ModifyProtectionRuleCacheStatusRequest
	GetRuleId() *int64
}

type ModifyProtectionRuleCacheStatusRequest struct {
	// The protection module. Set the value to **tamperproof**.
	//
	// This parameter is required.
	//
	// example:
	//
	// tamperproof
	DefenseType *string `json:"DefenseType,omitempty" xml:"DefenseType,omitempty"`
	// The domain name that has been added.
	//
	// This parameter is required.
	//
	// example:
	//
	// www.example.com
	Domain *string `json:"Domain,omitempty" xml:"Domain,omitempty"`
	// Instance ID of the WAF instance.
	//
	// > Call the [DescribeInstanceInfo](https://help.aliyun.com/document_detail/140857.html) operation to query instance ID of the current WAF instance.
	//
	// This parameter is required.
	//
	// example:
	//
	// waf_elasticity-cn-0xldbqt****
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// The region where the WAF instance is deployed. Valid values:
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
	// The ID of the rule.
	//
	// > Call the [DescribeProtectionModuleRules](https://help.aliyun.com/document_detail/100398.html) operation to query the IDs of all rules.
	//
	// This parameter is required.
	//
	// example:
	//
	// 42755
	RuleId *int64 `json:"RuleId,omitempty" xml:"RuleId,omitempty"`
}

func (s ModifyProtectionRuleCacheStatusRequest) String() string {
	return dara.Prettify(s)
}

func (s ModifyProtectionRuleCacheStatusRequest) GoString() string {
	return s.String()
}

func (s *ModifyProtectionRuleCacheStatusRequest) GetDefenseType() *string {
	return s.DefenseType
}

func (s *ModifyProtectionRuleCacheStatusRequest) GetDomain() *string {
	return s.Domain
}

func (s *ModifyProtectionRuleCacheStatusRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *ModifyProtectionRuleCacheStatusRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *ModifyProtectionRuleCacheStatusRequest) GetResourceGroupId() *string {
	return s.ResourceGroupId
}

func (s *ModifyProtectionRuleCacheStatusRequest) GetRuleId() *int64 {
	return s.RuleId
}

func (s *ModifyProtectionRuleCacheStatusRequest) SetDefenseType(v string) *ModifyProtectionRuleCacheStatusRequest {
	s.DefenseType = &v
	return s
}

func (s *ModifyProtectionRuleCacheStatusRequest) SetDomain(v string) *ModifyProtectionRuleCacheStatusRequest {
	s.Domain = &v
	return s
}

func (s *ModifyProtectionRuleCacheStatusRequest) SetInstanceId(v string) *ModifyProtectionRuleCacheStatusRequest {
	s.InstanceId = &v
	return s
}

func (s *ModifyProtectionRuleCacheStatusRequest) SetRegionId(v string) *ModifyProtectionRuleCacheStatusRequest {
	s.RegionId = &v
	return s
}

func (s *ModifyProtectionRuleCacheStatusRequest) SetResourceGroupId(v string) *ModifyProtectionRuleCacheStatusRequest {
	s.ResourceGroupId = &v
	return s
}

func (s *ModifyProtectionRuleCacheStatusRequest) SetRuleId(v int64) *ModifyProtectionRuleCacheStatusRequest {
	s.RuleId = &v
	return s
}

func (s *ModifyProtectionRuleCacheStatusRequest) Validate() error {
	return dara.Validate(s)
}
