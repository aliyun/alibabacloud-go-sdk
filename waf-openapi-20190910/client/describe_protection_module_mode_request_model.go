// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeProtectionModuleModeRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDefenseType(v string) *DescribeProtectionModuleModeRequest
	GetDefenseType() *string
	SetDomain(v string) *DescribeProtectionModuleModeRequest
	GetDomain() *string
	SetInstanceId(v string) *DescribeProtectionModuleModeRequest
	GetInstanceId() *string
	SetRegionId(v string) *DescribeProtectionModuleModeRequest
	GetRegionId() *string
	SetResourceGroupId(v string) *DescribeProtectionModuleModeRequest
	GetResourceGroupId() *string
}

type DescribeProtectionModuleModeRequest struct {
	// The protection module whose pattern you want to query. Valid values:
	//
	// - **waf**: the rule protection engine.
	//
	// - **dld**: the deep learning engine.
	//
	// - **ac_cc**: HTTP flood protection.
	//
	// - **antifraud**: data risk control.
	//
	// - **normalized**: proactive defense.
	//
	// This parameter is required.
	//
	// example:
	//
	// waf
	DefenseType *string `json:"DefenseType,omitempty" xml:"DefenseType,omitempty"`
	// The domain name of the website to query.
	//
	// > The domain name must be added to WAF for protection. You can call the [DescribeDomainList](https://help.aliyun.com/document_detail/255880.html) operation to query all domain names that are added to WAF.
	//
	// This parameter is required.
	//
	// example:
	//
	// www.aliyundoc.com
	Domain *string `json:"Domain,omitempty" xml:"Domain,omitempty"`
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
	// The region where the WAF instance resides. Valid values: cn-hangzhou (the Chinese mainland) and ap-southeast-1 (outside the Chinese mainland).
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The ID of the resource group to which the domain name belongs in Resource Management. If you do not specify this parameter, the default resource group is used.
	//
	// example:
	//
	// rg-atstuj3rtop****
	ResourceGroupId *string `json:"ResourceGroupId,omitempty" xml:"ResourceGroupId,omitempty"`
}

func (s DescribeProtectionModuleModeRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeProtectionModuleModeRequest) GoString() string {
	return s.String()
}

func (s *DescribeProtectionModuleModeRequest) GetDefenseType() *string {
	return s.DefenseType
}

func (s *DescribeProtectionModuleModeRequest) GetDomain() *string {
	return s.Domain
}

func (s *DescribeProtectionModuleModeRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *DescribeProtectionModuleModeRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *DescribeProtectionModuleModeRequest) GetResourceGroupId() *string {
	return s.ResourceGroupId
}

func (s *DescribeProtectionModuleModeRequest) SetDefenseType(v string) *DescribeProtectionModuleModeRequest {
	s.DefenseType = &v
	return s
}

func (s *DescribeProtectionModuleModeRequest) SetDomain(v string) *DescribeProtectionModuleModeRequest {
	s.Domain = &v
	return s
}

func (s *DescribeProtectionModuleModeRequest) SetInstanceId(v string) *DescribeProtectionModuleModeRequest {
	s.InstanceId = &v
	return s
}

func (s *DescribeProtectionModuleModeRequest) SetRegionId(v string) *DescribeProtectionModuleModeRequest {
	s.RegionId = &v
	return s
}

func (s *DescribeProtectionModuleModeRequest) SetResourceGroupId(v string) *DescribeProtectionModuleModeRequest {
	s.ResourceGroupId = &v
	return s
}

func (s *DescribeProtectionModuleModeRequest) Validate() error {
	return dara.Validate(s)
}
