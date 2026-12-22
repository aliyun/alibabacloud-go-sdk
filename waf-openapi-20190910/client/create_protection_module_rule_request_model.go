// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateProtectionModuleRuleRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDefenseType(v string) *CreateProtectionModuleRuleRequest
	GetDefenseType() *string
	SetDomain(v string) *CreateProtectionModuleRuleRequest
	GetDomain() *string
	SetInstanceId(v string) *CreateProtectionModuleRuleRequest
	GetInstanceId() *string
	SetRegionId(v string) *CreateProtectionModuleRuleRequest
	GetRegionId() *string
	SetResourceGroupId(v string) *CreateProtectionModuleRuleRequest
	GetResourceGroupId() *string
	SetRule(v string) *CreateProtectionModuleRuleRequest
	GetRule() *string
}

type CreateProtectionModuleRuleRequest struct {
	// The protection feature to configure. Valid values:
	//
	// - **waf-codec**: decoding settings of the rule protection DPI engine.
	//
	// - **tamperproof**: website tamper-proofing rule configuration.
	//
	// - **dlp**: sensitive information leakage prevention rule configuration.
	//
	// - **ng_account**: account security rule configuration.
	//
	// - **antifraud**: data risk control request configuration.
	//
	// - **antifraud_js**: data risk control JavaScript insertion page configuration.
	//
	// - **bot_algorithm**: intelligent algorithm rules for bot management.
	//
	// - **bot_wxbb_pkg**: version protection rules for app protection.
	//
	// - **bot_wxbb**: path protection rules for app protection.
	//
	// - **ac_custom**: custom protection policy rule configuration.
	//
	// - **whitelist**: whitelist rule configuration.
	//
	// This parameter is required.
	//
	// example:
	//
	// ac_custom
	DefenseType *string `json:"DefenseType,omitempty" xml:"DefenseType,omitempty"`
	// The domain name for which you want to add a protection rule configuration.
	//
	// > You can call the [DescribeDomainNames](https://help.aliyun.com/document_detail/86373.html) operation to query all domain names that are added to WAF for protection.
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
	// waf-cn-0xldbqt****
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
	// The ID of the resource group to which the WAF instance belongs in Resource Management. Default value: empty, which indicates the default resource group.
	//
	// For more information about resource groups, see [Create a resource group](https://help.aliyun.com/document_detail/94485.html).
	//
	// example:
	//
	// rg-atstuj3rtop****
	ResourceGroupId *string `json:"ResourceGroupId,omitempty" xml:"ResourceGroupId,omitempty"`
	// The rule configuration content, which is a JSON string constructed from a series of parameters.
	//
	// > The specific parameters vary based on the specified protection module (**DefenseType**). For more information, see the detailed description of the Rule parameter.
	//
	// This parameter is required.
	//
	// example:
	//
	// {"action":"monitor","name":"test","scene":"custom_acl","conditions":[{"opCode":1,"key":"URL","values":"/example"}]}
	Rule *string `json:"Rule,omitempty" xml:"Rule,omitempty"`
}

func (s CreateProtectionModuleRuleRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateProtectionModuleRuleRequest) GoString() string {
	return s.String()
}

func (s *CreateProtectionModuleRuleRequest) GetDefenseType() *string {
	return s.DefenseType
}

func (s *CreateProtectionModuleRuleRequest) GetDomain() *string {
	return s.Domain
}

func (s *CreateProtectionModuleRuleRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *CreateProtectionModuleRuleRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *CreateProtectionModuleRuleRequest) GetResourceGroupId() *string {
	return s.ResourceGroupId
}

func (s *CreateProtectionModuleRuleRequest) GetRule() *string {
	return s.Rule
}

func (s *CreateProtectionModuleRuleRequest) SetDefenseType(v string) *CreateProtectionModuleRuleRequest {
	s.DefenseType = &v
	return s
}

func (s *CreateProtectionModuleRuleRequest) SetDomain(v string) *CreateProtectionModuleRuleRequest {
	s.Domain = &v
	return s
}

func (s *CreateProtectionModuleRuleRequest) SetInstanceId(v string) *CreateProtectionModuleRuleRequest {
	s.InstanceId = &v
	return s
}

func (s *CreateProtectionModuleRuleRequest) SetRegionId(v string) *CreateProtectionModuleRuleRequest {
	s.RegionId = &v
	return s
}

func (s *CreateProtectionModuleRuleRequest) SetResourceGroupId(v string) *CreateProtectionModuleRuleRequest {
	s.ResourceGroupId = &v
	return s
}

func (s *CreateProtectionModuleRuleRequest) SetRule(v string) *CreateProtectionModuleRuleRequest {
	s.Rule = &v
	return s
}

func (s *CreateProtectionModuleRuleRequest) Validate() error {
	return dara.Validate(s)
}
