// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSetDomainRuleGroupRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDomains(v string) *SetDomainRuleGroupRequest
	GetDomains() *string
	SetInstanceId(v string) *SetDomainRuleGroupRequest
	GetInstanceId() *string
	SetRegionId(v string) *SetDomainRuleGroupRequest
	GetRegionId() *string
	SetResourceGroupId(v string) *SetDomainRuleGroupRequest
	GetResourceGroupId() *string
	SetRuleGroupId(v int64) *SetDomainRuleGroupRequest
	GetRuleGroupId() *int64
	SetWafAiStatus(v int32) *SetDomainRuleGroupRequest
	GetWafAiStatus() *int32
	SetWafVersion(v int64) *SetDomainRuleGroupRequest
	GetWafVersion() *int64
}

type SetDomainRuleGroupRequest struct {
	// The list of domain names for which you want to configure the protection rule group. The value is a string converted from an array.
	//
	// You can configure multiple domain names at a time in the following format: `["<Domain name 1>","<Domain name 2>",...]`.
	//
	// > You can call the [DescribeDomainList](https://help.aliyun.com/document_detail/255880.html) operation to query all domain names that are added to WAF.
	//
	// This parameter is required.
	//
	// example:
	//
	// ["www.aliyundoc.com"]
	Domains *string `json:"Domains,omitempty" xml:"Domains,omitempty"`
	// Instance ID of the WAF instance.
	//
	// > You can call the [DescribeInstanceInfo](https://help.aliyun.com/document_detail/140857.html) operation to query instance ID of the current WAF instance.
	//
	// This parameter is required.
	//
	// example:
	//
	// waf-cn-tl32ast****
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
	// The ID of the resource group to which the website domain name belongs in Resource Management.
	//
	// If you do not specify this parameter, the default resource group is used.
	//
	// example:
	//
	// rg-acfm2pz25js****
	ResourceGroupId *string `json:"ResourceGroupId,omitempty" xml:"ResourceGroupId,omitempty"`
	// The ID of the protection rule group to be applied to the rule protection engine. Valid values:
	//
	// - **1011**: the built-in strict rule group of WAF.
	//
	// - **1012**: the built-in medium rule group of WAF.
	//
	// - **1013**: the built-in loose rule group of WAF.
	//
	// In addition to the preceding built-in rule groups, you can also specify the ID of a custom rule group.
	//
	// > You can obtain the ID of a custom rule group on the **Protection Rule Group*	- page in the [Web Application Firewall console](https://yundun.console.aliyun.com/?p=wafnext).
	//
	// This parameter is required.
	//
	// example:
	//
	// 1012
	RuleGroupId *int64 `json:"RuleGroupId,omitempty" xml:"RuleGroupId,omitempty"`
	// Specifies whether to enable the intelligent rule hosting feature. Valid values:
	//
	// - **0**: disables the feature.
	//
	// - **1**: enables the feature. This is the default value.
	//
	// Intelligent rule hosting allows WAF to intelligently learn the behavior patterns of historical service traffic, identify protection rules that may cause false positives for normal services, and automatically configure the web intrusion protection whitelist to bypass the corresponding protection rules in specific service protection scenarios. After the risk of false positives is eliminated, the bypassed protection rules are restored.
	//
	// example:
	//
	// 1
	WafAiStatus *int32 `json:"WafAiStatus,omitempty" xml:"WafAiStatus,omitempty"`
	// The version number configured for the current settings to implement optimistic locking.
	//
	// example:
	//
	// 1
	WafVersion *int64 `json:"WafVersion,omitempty" xml:"WafVersion,omitempty"`
}

func (s SetDomainRuleGroupRequest) String() string {
	return dara.Prettify(s)
}

func (s SetDomainRuleGroupRequest) GoString() string {
	return s.String()
}

func (s *SetDomainRuleGroupRequest) GetDomains() *string {
	return s.Domains
}

func (s *SetDomainRuleGroupRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *SetDomainRuleGroupRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *SetDomainRuleGroupRequest) GetResourceGroupId() *string {
	return s.ResourceGroupId
}

func (s *SetDomainRuleGroupRequest) GetRuleGroupId() *int64 {
	return s.RuleGroupId
}

func (s *SetDomainRuleGroupRequest) GetWafAiStatus() *int32 {
	return s.WafAiStatus
}

func (s *SetDomainRuleGroupRequest) GetWafVersion() *int64 {
	return s.WafVersion
}

func (s *SetDomainRuleGroupRequest) SetDomains(v string) *SetDomainRuleGroupRequest {
	s.Domains = &v
	return s
}

func (s *SetDomainRuleGroupRequest) SetInstanceId(v string) *SetDomainRuleGroupRequest {
	s.InstanceId = &v
	return s
}

func (s *SetDomainRuleGroupRequest) SetRegionId(v string) *SetDomainRuleGroupRequest {
	s.RegionId = &v
	return s
}

func (s *SetDomainRuleGroupRequest) SetResourceGroupId(v string) *SetDomainRuleGroupRequest {
	s.ResourceGroupId = &v
	return s
}

func (s *SetDomainRuleGroupRequest) SetRuleGroupId(v int64) *SetDomainRuleGroupRequest {
	s.RuleGroupId = &v
	return s
}

func (s *SetDomainRuleGroupRequest) SetWafAiStatus(v int32) *SetDomainRuleGroupRequest {
	s.WafAiStatus = &v
	return s
}

func (s *SetDomainRuleGroupRequest) SetWafVersion(v int64) *SetDomainRuleGroupRequest {
	s.WafVersion = &v
	return s
}

func (s *SetDomainRuleGroupRequest) Validate() error {
	return dara.Validate(s)
}
