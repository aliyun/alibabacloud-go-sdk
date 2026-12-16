// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateMajorProtectionBlackIpRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDescription(v string) *CreateMajorProtectionBlackIpRequest
	GetDescription() *string
	SetExpiredTime(v int64) *CreateMajorProtectionBlackIpRequest
	GetExpiredTime() *int64
	SetInstanceId(v string) *CreateMajorProtectionBlackIpRequest
	GetInstanceId() *string
	SetIpList(v string) *CreateMajorProtectionBlackIpRequest
	GetIpList() *string
	SetRegionId(v string) *CreateMajorProtectionBlackIpRequest
	GetRegionId() *string
	SetResourceManagerResourceGroupId(v string) *CreateMajorProtectionBlackIpRequest
	GetResourceManagerResourceGroupId() *string
	SetRuleId(v int64) *CreateMajorProtectionBlackIpRequest
	GetRuleId() *int64
	SetTemplateId(v int64) *CreateMajorProtectionBlackIpRequest
	GetTemplateId() *int64
}

type CreateMajorProtectionBlackIpRequest struct {
	// The description of the IP blacklist.
	//
	// example:
	//
	// Protection for major events
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The expiration timestamp of the rule. Unit: seconds.
	//
	// > A value of **0*	- indicates that the rule takes effect permanently.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1716528465
	ExpiredTime *int64 `json:"ExpiredTime,omitempty" xml:"ExpiredTime,omitempty"`
	// The WAF instance ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// waf_v3prepaid_public_cn-2r42s6y****
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// The IP blacklist to be added. You can specify custom IP addresses or CIDR blocks for the IP blacklist. Both IPv4 and IPv6 addresses are supported. Separate multiple IP addresses with commas (,).
	//
	// For more information, see [Critical event protection](https://help.aliyun.com/document_detail/425591.html).
	//
	// This parameter is required.
	//
	// example:
	//
	// 192.0.XX.XX,192.0.XX.XX/24
	IpList *string `json:"IpList,omitempty" xml:"IpList,omitempty"`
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
	// rg-acfm***q
	ResourceManagerResourceGroupId *string `json:"ResourceManagerResourceGroupId,omitempty" xml:"ResourceManagerResourceGroupId,omitempty"`
	// The ID of the IP blacklist rule for critical event protection.
	//
	// This parameter is required.
	//
	// example:
	//
	// 232324
	RuleId *int64 `json:"RuleId,omitempty" xml:"RuleId,omitempty"`
	// The ID of the protection rule template for critical event protection.
	//
	// > You must set this parameter to the ID of a protection template of the critical event protection type. You can create this type of template only after you purchase critical event protection through a separate upgrade.
	//
	// >
	//
	// > For more information about how to enable critical event protection and create a protection rule template for critical event protection, see [Critical event protection](https://help.aliyun.com/document_detail/425591.html).
	//
	// This parameter is required.
	//
	// example:
	//
	// 2221
	TemplateId *int64 `json:"TemplateId,omitempty" xml:"TemplateId,omitempty"`
}

func (s CreateMajorProtectionBlackIpRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateMajorProtectionBlackIpRequest) GoString() string {
	return s.String()
}

func (s *CreateMajorProtectionBlackIpRequest) GetDescription() *string {
	return s.Description
}

func (s *CreateMajorProtectionBlackIpRequest) GetExpiredTime() *int64 {
	return s.ExpiredTime
}

func (s *CreateMajorProtectionBlackIpRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *CreateMajorProtectionBlackIpRequest) GetIpList() *string {
	return s.IpList
}

func (s *CreateMajorProtectionBlackIpRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *CreateMajorProtectionBlackIpRequest) GetResourceManagerResourceGroupId() *string {
	return s.ResourceManagerResourceGroupId
}

func (s *CreateMajorProtectionBlackIpRequest) GetRuleId() *int64 {
	return s.RuleId
}

func (s *CreateMajorProtectionBlackIpRequest) GetTemplateId() *int64 {
	return s.TemplateId
}

func (s *CreateMajorProtectionBlackIpRequest) SetDescription(v string) *CreateMajorProtectionBlackIpRequest {
	s.Description = &v
	return s
}

func (s *CreateMajorProtectionBlackIpRequest) SetExpiredTime(v int64) *CreateMajorProtectionBlackIpRequest {
	s.ExpiredTime = &v
	return s
}

func (s *CreateMajorProtectionBlackIpRequest) SetInstanceId(v string) *CreateMajorProtectionBlackIpRequest {
	s.InstanceId = &v
	return s
}

func (s *CreateMajorProtectionBlackIpRequest) SetIpList(v string) *CreateMajorProtectionBlackIpRequest {
	s.IpList = &v
	return s
}

func (s *CreateMajorProtectionBlackIpRequest) SetRegionId(v string) *CreateMajorProtectionBlackIpRequest {
	s.RegionId = &v
	return s
}

func (s *CreateMajorProtectionBlackIpRequest) SetResourceManagerResourceGroupId(v string) *CreateMajorProtectionBlackIpRequest {
	s.ResourceManagerResourceGroupId = &v
	return s
}

func (s *CreateMajorProtectionBlackIpRequest) SetRuleId(v int64) *CreateMajorProtectionBlackIpRequest {
	s.RuleId = &v
	return s
}

func (s *CreateMajorProtectionBlackIpRequest) SetTemplateId(v int64) *CreateMajorProtectionBlackIpRequest {
	s.TemplateId = &v
	return s
}

func (s *CreateMajorProtectionBlackIpRequest) Validate() error {
	return dara.Validate(s)
}
