// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyProtectionModuleRuleRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDefenseType(v string) *ModifyProtectionModuleRuleRequest
	GetDefenseType() *string
	SetDomain(v string) *ModifyProtectionModuleRuleRequest
	GetDomain() *string
	SetInstanceId(v string) *ModifyProtectionModuleRuleRequest
	GetInstanceId() *string
	SetLockVersion(v int64) *ModifyProtectionModuleRuleRequest
	GetLockVersion() *int64
	SetRegionId(v string) *ModifyProtectionModuleRuleRequest
	GetRegionId() *string
	SetResourceGroupId(v string) *ModifyProtectionModuleRuleRequest
	GetResourceGroupId() *string
	SetRule(v string) *ModifyProtectionModuleRuleRequest
	GetRule() *string
	SetRuleId(v int64) *ModifyProtectionModuleRuleRequest
	GetRuleId() *int64
}

type ModifyProtectionModuleRuleRequest struct {
	// The protection feature module to which the rule configuration belongs. Valid values:
	//
	// - **tamperproof**: web tamper-proofing rules.
	//
	// - **dlp**: sensitive information leak prevention rules.
	//
	// - **ng_account**: account security rules.
	//
	// - **bot_intelligence**: crawler threat intelligence.
	//
	// - **antifraud**: data risk control protection requests.
	//
	// - **antifraud_js**: data risk control JS insertion pages.
	//
	// - **bot_algorithm**: intelligent algorithm rules for bot management.
	//
	// - **bot_wxbb_pkg**: version protection rules for app protection.
	//
	// - **bot_wxbb**: path protection rules for app protection.
	//
	// - **ac_blacklist**: IP blacklist rules.
	//
	// - **ac_highfreq**: automatic blocking rules for high-frequency web attack IP addresses.
	//
	// - **ac_dirscan**: folder scan protection rules.
	//
	// - **ac_custom**: custom mitigation policy rules.
	//
	// - **whitelist**: whitelist rules.
	//
	// This parameter is required.
	//
	// example:
	//
	// ac_custom
	DefenseType *string `json:"DefenseType,omitempty" xml:"DefenseType,omitempty"`
	// The domain name whose rule configurations you want to modify.
	//
	// > You can call [DescribeDomainNames](https://help.aliyun.com/document_detail/86373.html) to query all domain names that are added to WAF for protection.
	//
	// This parameter is required.
	//
	// example:
	//
	// www.example.com
	Domain *string `json:"Domain,omitempty" xml:"Domain,omitempty"`
	// Instance ID of the WAF instance.
	//
	// > You can call [DescribeInstanceInfo](https://help.aliyun.com/document_detail/140857.html) to query instance ID of the current WAF instance.
	//
	// This parameter is required.
	//
	// example:
	//
	// waf-cn-0xldbqt****
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// The version number of the rule configuration to modify.
	//
	// > You can call [DescribeProtectionModuleRules](https://help.aliyun.com/document_detail/100398.html) to query the version number of a rule configuration.
	//
	// This parameter is required.
	//
	// example:
	//
	// 2
	LockVersion *int64 `json:"LockVersion,omitempty" xml:"LockVersion,omitempty"`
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
	// The ID of the resource group.
	//
	// example:
	//
	// rg-aek2lav****s77i
	ResourceGroupId *string `json:"ResourceGroupId,omitempty" xml:"ResourceGroupId,omitempty"`
	// The rule configuration content, specified as a string converted from a JSON object constructed with a series of parameters.
	//
	// > The specific parameters vary depending on the protection module configuration (**DefenseType**) you specify. For more information, see the detailed description of the Rule parameter.
	//
	// This parameter is required.
	//
	// example:
	//
	// {"action":"monitor","name":"test","scene":"custom_acl","conditions":[{"opCode":1,"key":"URL","values":"/example"}]}
	Rule *string `json:"Rule,omitempty" xml:"Rule,omitempty"`
	// The ID of the rule configuration to modify.
	//
	// > You can call [DescribeProtectionModuleRules](https://help.aliyun.com/document_detail/100398.html) to query the IDs of all created rules.
	//
	// This parameter is required.
	//
	// example:
	//
	// 369998
	RuleId *int64 `json:"RuleId,omitempty" xml:"RuleId,omitempty"`
}

func (s ModifyProtectionModuleRuleRequest) String() string {
	return dara.Prettify(s)
}

func (s ModifyProtectionModuleRuleRequest) GoString() string {
	return s.String()
}

func (s *ModifyProtectionModuleRuleRequest) GetDefenseType() *string {
	return s.DefenseType
}

func (s *ModifyProtectionModuleRuleRequest) GetDomain() *string {
	return s.Domain
}

func (s *ModifyProtectionModuleRuleRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *ModifyProtectionModuleRuleRequest) GetLockVersion() *int64 {
	return s.LockVersion
}

func (s *ModifyProtectionModuleRuleRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *ModifyProtectionModuleRuleRequest) GetResourceGroupId() *string {
	return s.ResourceGroupId
}

func (s *ModifyProtectionModuleRuleRequest) GetRule() *string {
	return s.Rule
}

func (s *ModifyProtectionModuleRuleRequest) GetRuleId() *int64 {
	return s.RuleId
}

func (s *ModifyProtectionModuleRuleRequest) SetDefenseType(v string) *ModifyProtectionModuleRuleRequest {
	s.DefenseType = &v
	return s
}

func (s *ModifyProtectionModuleRuleRequest) SetDomain(v string) *ModifyProtectionModuleRuleRequest {
	s.Domain = &v
	return s
}

func (s *ModifyProtectionModuleRuleRequest) SetInstanceId(v string) *ModifyProtectionModuleRuleRequest {
	s.InstanceId = &v
	return s
}

func (s *ModifyProtectionModuleRuleRequest) SetLockVersion(v int64) *ModifyProtectionModuleRuleRequest {
	s.LockVersion = &v
	return s
}

func (s *ModifyProtectionModuleRuleRequest) SetRegionId(v string) *ModifyProtectionModuleRuleRequest {
	s.RegionId = &v
	return s
}

func (s *ModifyProtectionModuleRuleRequest) SetResourceGroupId(v string) *ModifyProtectionModuleRuleRequest {
	s.ResourceGroupId = &v
	return s
}

func (s *ModifyProtectionModuleRuleRequest) SetRule(v string) *ModifyProtectionModuleRuleRequest {
	s.Rule = &v
	return s
}

func (s *ModifyProtectionModuleRuleRequest) SetRuleId(v int64) *ModifyProtectionModuleRuleRequest {
	s.RuleId = &v
	return s
}

func (s *ModifyProtectionModuleRuleRequest) Validate() error {
	return dara.Validate(s)
}
