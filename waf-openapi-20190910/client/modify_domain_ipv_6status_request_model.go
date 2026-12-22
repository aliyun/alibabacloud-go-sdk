// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyDomainIpv6StatusRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDomain(v string) *ModifyDomainIpv6StatusRequest
	GetDomain() *string
	SetEnabled(v string) *ModifyDomainIpv6StatusRequest
	GetEnabled() *string
	SetInstanceId(v string) *ModifyDomainIpv6StatusRequest
	GetInstanceId() *string
	SetRegionId(v string) *ModifyDomainIpv6StatusRequest
	GetRegionId() *string
	SetResourceGroupId(v string) *ModifyDomainIpv6StatusRequest
	GetResourceGroupId() *string
}

type ModifyDomainIpv6StatusRequest struct {
	// The name of the added domain.
	//
	// This parameter is required.
	//
	// example:
	//
	// www.example.com
	Domain *string `json:"Domain,omitempty" xml:"Domain,omitempty"`
	// Specifies whether to enable IPv6 security protection. Valid values:
	//
	// - **0**: Disables the feature.
	//
	// - **1**: Enables the feature.
	//
	// This parameter is required.
	//
	// example:
	//
	// 0
	Enabled *string `json:"Enabled,omitempty" xml:"Enabled,omitempty"`
	// The ID of the WAF instance.
	//
	// > You can call the [DescribeInstanceInfo](https://help.aliyun.com/document_detail/140857.html) operation to query the current WAF instance ID.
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
	// The ID of the resource group to which the WAF instance belongs in Resource Management.
	//
	// If you do not specify this parameter, the default resource group is used.
	//
	// example:
	//
	// rg-acfm2pz25js****
	ResourceGroupId *string `json:"ResourceGroupId,omitempty" xml:"ResourceGroupId,omitempty"`
}

func (s ModifyDomainIpv6StatusRequest) String() string {
	return dara.Prettify(s)
}

func (s ModifyDomainIpv6StatusRequest) GoString() string {
	return s.String()
}

func (s *ModifyDomainIpv6StatusRequest) GetDomain() *string {
	return s.Domain
}

func (s *ModifyDomainIpv6StatusRequest) GetEnabled() *string {
	return s.Enabled
}

func (s *ModifyDomainIpv6StatusRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *ModifyDomainIpv6StatusRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *ModifyDomainIpv6StatusRequest) GetResourceGroupId() *string {
	return s.ResourceGroupId
}

func (s *ModifyDomainIpv6StatusRequest) SetDomain(v string) *ModifyDomainIpv6StatusRequest {
	s.Domain = &v
	return s
}

func (s *ModifyDomainIpv6StatusRequest) SetEnabled(v string) *ModifyDomainIpv6StatusRequest {
	s.Enabled = &v
	return s
}

func (s *ModifyDomainIpv6StatusRequest) SetInstanceId(v string) *ModifyDomainIpv6StatusRequest {
	s.InstanceId = &v
	return s
}

func (s *ModifyDomainIpv6StatusRequest) SetRegionId(v string) *ModifyDomainIpv6StatusRequest {
	s.RegionId = &v
	return s
}

func (s *ModifyDomainIpv6StatusRequest) SetResourceGroupId(v string) *ModifyDomainIpv6StatusRequest {
	s.ResourceGroupId = &v
	return s
}

func (s *ModifyDomainIpv6StatusRequest) Validate() error {
	return dara.Validate(s)
}
