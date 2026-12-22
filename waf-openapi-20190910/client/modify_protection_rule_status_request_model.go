// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyProtectionRuleStatusRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDefenseType(v string) *ModifyProtectionRuleStatusRequest
	GetDefenseType() *string
	SetDomain(v string) *ModifyProtectionRuleStatusRequest
	GetDomain() *string
	SetInstanceId(v string) *ModifyProtectionRuleStatusRequest
	GetInstanceId() *string
	SetLockVersion(v int64) *ModifyProtectionRuleStatusRequest
	GetLockVersion() *int64
	SetRegionId(v string) *ModifyProtectionRuleStatusRequest
	GetRegionId() *string
	SetResourceGroupId(v string) *ModifyProtectionRuleStatusRequest
	GetResourceGroupId() *string
	SetRuleId(v int64) *ModifyProtectionRuleStatusRequest
	GetRuleId() *int64
	SetRuleStatus(v int32) *ModifyProtectionRuleStatusRequest
	GetRuleStatus() *int32
}

type ModifyProtectionRuleStatusRequest struct {
	// The protection feature module. Valid values:
	//
	// - **tamperproof**: web tamper-proofing
	//
	// - **bot_crawler**: the legitimate search engine whitelist in the legitimate crawlers feature module
	//
	// - **bot_intelligence**: crawler threat intelligence
	//
	// - **ac_custom**: custom protection policy
	//
	// - **whitelist**: website whitelist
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
	// > You can call the [DescribeInstanceInfo](https://help.aliyun.com/document_detail/140857.html) operation to query instance ID of the current WAF instance.
	//
	// This parameter is required.
	//
	// example:
	//
	// waf_elasticity-cn-0xldbqt****
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// The version number of the rule configuration record.
	//
	// This parameter is required.
	//
	// example:
	//
	// 2
	LockVersion *int64 `json:"LockVersion,omitempty" xml:"LockVersion,omitempty"`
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
	// The ID of the resource group to which the WAF instance belongs in Resource Management. By default, this parameter is empty, which indicates that the instance belongs to the default resource group.
	//
	// For more information about resource groups, see [Create a resource group](https://help.aliyun.com/document_detail/94485.html).
	//
	// example:
	//
	// rg-atstuj3rtop****
	ResourceGroupId *string `json:"ResourceGroupId,omitempty" xml:"ResourceGroupId,omitempty"`
	// The ID of the protection rule.
	//
	// > You can call the [DescribeProtectionModuleRules](https://help.aliyun.com/document_detail/100398.html) operation to query all rule IDs.
	//
	// This parameter is required.
	//
	// example:
	//
	// 42755
	RuleId *int64 `json:"RuleId,omitempty" xml:"RuleId,omitempty"`
	// The status of the protection rule. Valid values:
	//
	// - **0**: disabled
	//
	// - **1**: enabled.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1
	RuleStatus *int32 `json:"RuleStatus,omitempty" xml:"RuleStatus,omitempty"`
}

func (s ModifyProtectionRuleStatusRequest) String() string {
	return dara.Prettify(s)
}

func (s ModifyProtectionRuleStatusRequest) GoString() string {
	return s.String()
}

func (s *ModifyProtectionRuleStatusRequest) GetDefenseType() *string {
	return s.DefenseType
}

func (s *ModifyProtectionRuleStatusRequest) GetDomain() *string {
	return s.Domain
}

func (s *ModifyProtectionRuleStatusRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *ModifyProtectionRuleStatusRequest) GetLockVersion() *int64 {
	return s.LockVersion
}

func (s *ModifyProtectionRuleStatusRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *ModifyProtectionRuleStatusRequest) GetResourceGroupId() *string {
	return s.ResourceGroupId
}

func (s *ModifyProtectionRuleStatusRequest) GetRuleId() *int64 {
	return s.RuleId
}

func (s *ModifyProtectionRuleStatusRequest) GetRuleStatus() *int32 {
	return s.RuleStatus
}

func (s *ModifyProtectionRuleStatusRequest) SetDefenseType(v string) *ModifyProtectionRuleStatusRequest {
	s.DefenseType = &v
	return s
}

func (s *ModifyProtectionRuleStatusRequest) SetDomain(v string) *ModifyProtectionRuleStatusRequest {
	s.Domain = &v
	return s
}

func (s *ModifyProtectionRuleStatusRequest) SetInstanceId(v string) *ModifyProtectionRuleStatusRequest {
	s.InstanceId = &v
	return s
}

func (s *ModifyProtectionRuleStatusRequest) SetLockVersion(v int64) *ModifyProtectionRuleStatusRequest {
	s.LockVersion = &v
	return s
}

func (s *ModifyProtectionRuleStatusRequest) SetRegionId(v string) *ModifyProtectionRuleStatusRequest {
	s.RegionId = &v
	return s
}

func (s *ModifyProtectionRuleStatusRequest) SetResourceGroupId(v string) *ModifyProtectionRuleStatusRequest {
	s.ResourceGroupId = &v
	return s
}

func (s *ModifyProtectionRuleStatusRequest) SetRuleId(v int64) *ModifyProtectionRuleStatusRequest {
	s.RuleId = &v
	return s
}

func (s *ModifyProtectionRuleStatusRequest) SetRuleStatus(v int32) *ModifyProtectionRuleStatusRequest {
	s.RuleStatus = &v
	return s
}

func (s *ModifyProtectionRuleStatusRequest) Validate() error {
	return dara.Validate(s)
}
