// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteProtectionModuleRuleRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDefenseType(v string) *DeleteProtectionModuleRuleRequest
	GetDefenseType() *string
	SetDomain(v string) *DeleteProtectionModuleRuleRequest
	GetDomain() *string
	SetInstanceId(v string) *DeleteProtectionModuleRuleRequest
	GetInstanceId() *string
	SetRegionId(v string) *DeleteProtectionModuleRuleRequest
	GetRegionId() *string
	SetResourceGroupId(v string) *DeleteProtectionModuleRuleRequest
	GetResourceGroupId() *string
	SetRuleId(v int64) *DeleteProtectionModuleRuleRequest
	GetRuleId() *int64
}

type DeleteProtectionModuleRuleRequest struct {
	// The protection feature module to which the rule to be deleted belongs. Valid values:
	//
	// - **waf-codec**: the decoding settings of the rule protection DPI engine
	//
	// - **tamperproof**: the website tamper-proofing rule configurations
	//
	// - **dlp**: the sensitive information leak prevention rule configurations
	//
	// - **ng_account**: the account security rule configurations
	//
	// - **antifraud**: the data risk control protection request configurations
	//
	// - **antifraud_js**: the JavaScript (JS) insertion page configurations for data risk control
	//
	// - **bot_algorithm**: the intelligent algorithm rules for bot management
	//
	// - **bot_wxbb_pkg**: the version protection rules for app protection
	//
	// - **bot_wxbb**: the path protection rules for app protection
	//
	// - **ac_custom**: the custom mitigation policy rule configurations
	//
	// - **whitelist**: the whitelist rule configurations
	//
	// This parameter is required.
	//
	// example:
	//
	// ac_custom
	DefenseType *string `json:"DefenseType,omitempty" xml:"DefenseType,omitempty"`
	// The domain name for which you want to delete the protection rule.
	//
	// > You can call [DescribeDomainList](https://help.aliyun.com/document_detail/255880.html) to query all domain names that are added to WAF.
	//
	// This parameter is required.
	//
	// example:
	//
	// www.aliyundoc.com
	Domain *string `json:"Domain,omitempty" xml:"Domain,omitempty"`
	// The ID of the WAF instance.
	//
	// > You can call [DescribeInstanceInfo](https://help.aliyun.com/document_detail/140857.html) to query the ID of the WAF instance.
	//
	// This parameter is required.
	//
	// example:
	//
	// waf-cn-mp9153****
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// The region where the WAF instance resides. Valid values:
	//
	// - **cn-hangzhou**: the Chinese mainland
	//
	// - **ap-southeast-1**: outside the Chinese mainland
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
	// rg-acfm2pz25js****
	ResourceGroupId *string `json:"ResourceGroupId,omitempty" xml:"ResourceGroupId,omitempty"`
	// The ID of the protection rule to be deleted.
	//
	// > You can call [DescribeProtectionModuleRules](https://help.aliyun.com/document_detail/100398.html) to query the IDs of all rules in a specified protection module.
	//
	// This parameter is required.
	//
	// example:
	//
	// 42754
	RuleId *int64 `json:"RuleId,omitempty" xml:"RuleId,omitempty"`
}

func (s DeleteProtectionModuleRuleRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteProtectionModuleRuleRequest) GoString() string {
	return s.String()
}

func (s *DeleteProtectionModuleRuleRequest) GetDefenseType() *string {
	return s.DefenseType
}

func (s *DeleteProtectionModuleRuleRequest) GetDomain() *string {
	return s.Domain
}

func (s *DeleteProtectionModuleRuleRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *DeleteProtectionModuleRuleRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *DeleteProtectionModuleRuleRequest) GetResourceGroupId() *string {
	return s.ResourceGroupId
}

func (s *DeleteProtectionModuleRuleRequest) GetRuleId() *int64 {
	return s.RuleId
}

func (s *DeleteProtectionModuleRuleRequest) SetDefenseType(v string) *DeleteProtectionModuleRuleRequest {
	s.DefenseType = &v
	return s
}

func (s *DeleteProtectionModuleRuleRequest) SetDomain(v string) *DeleteProtectionModuleRuleRequest {
	s.Domain = &v
	return s
}

func (s *DeleteProtectionModuleRuleRequest) SetInstanceId(v string) *DeleteProtectionModuleRuleRequest {
	s.InstanceId = &v
	return s
}

func (s *DeleteProtectionModuleRuleRequest) SetRegionId(v string) *DeleteProtectionModuleRuleRequest {
	s.RegionId = &v
	return s
}

func (s *DeleteProtectionModuleRuleRequest) SetResourceGroupId(v string) *DeleteProtectionModuleRuleRequest {
	s.ResourceGroupId = &v
	return s
}

func (s *DeleteProtectionModuleRuleRequest) SetRuleId(v int64) *DeleteProtectionModuleRuleRequest {
	s.RuleId = &v
	return s
}

func (s *DeleteProtectionModuleRuleRequest) Validate() error {
	return dara.Validate(s)
}
