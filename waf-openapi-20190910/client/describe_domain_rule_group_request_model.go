// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeDomainRuleGroupRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDomain(v string) *DescribeDomainRuleGroupRequest
	GetDomain() *string
	SetInstanceId(v string) *DescribeDomainRuleGroupRequest
	GetInstanceId() *string
	SetRegionId(v string) *DescribeDomainRuleGroupRequest
	GetRegionId() *string
	SetResourceGroupId(v string) *DescribeDomainRuleGroupRequest
	GetResourceGroupId() *string
}

type DescribeDomainRuleGroupRequest struct {
	// The domain name to query.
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
	// The ID of the resource group to which the WAF instance belongs in Resource Management. If this parameter is left empty, the WAF instance belongs to the default resource group.
	//
	// For more information about resource groups, see [Create a resource group](https://help.aliyun.com/document_detail/94485.html).
	//
	// example:
	//
	// rg-aek2oij****hbfi
	ResourceGroupId *string `json:"ResourceGroupId,omitempty" xml:"ResourceGroupId,omitempty"`
}

func (s DescribeDomainRuleGroupRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeDomainRuleGroupRequest) GoString() string {
	return s.String()
}

func (s *DescribeDomainRuleGroupRequest) GetDomain() *string {
	return s.Domain
}

func (s *DescribeDomainRuleGroupRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *DescribeDomainRuleGroupRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *DescribeDomainRuleGroupRequest) GetResourceGroupId() *string {
	return s.ResourceGroupId
}

func (s *DescribeDomainRuleGroupRequest) SetDomain(v string) *DescribeDomainRuleGroupRequest {
	s.Domain = &v
	return s
}

func (s *DescribeDomainRuleGroupRequest) SetInstanceId(v string) *DescribeDomainRuleGroupRequest {
	s.InstanceId = &v
	return s
}

func (s *DescribeDomainRuleGroupRequest) SetRegionId(v string) *DescribeDomainRuleGroupRequest {
	s.RegionId = &v
	return s
}

func (s *DescribeDomainRuleGroupRequest) SetResourceGroupId(v string) *DescribeDomainRuleGroupRequest {
	s.ResourceGroupId = &v
	return s
}

func (s *DescribeDomainRuleGroupRequest) Validate() error {
	return dara.Validate(s)
}
