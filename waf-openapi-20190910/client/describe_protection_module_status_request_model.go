// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeProtectionModuleStatusRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDefenseType(v string) *DescribeProtectionModuleStatusRequest
	GetDefenseType() *string
	SetDomain(v string) *DescribeProtectionModuleStatusRequest
	GetDomain() *string
	SetInstanceId(v string) *DescribeProtectionModuleStatusRequest
	GetInstanceId() *string
	SetRegionId(v string) *DescribeProtectionModuleStatusRequest
	GetRegionId() *string
	SetResourceGroupId(v string) *DescribeProtectionModuleStatusRequest
	GetResourceGroupId() *string
}

type DescribeProtectionModuleStatusRequest struct {
	// The WAF protection feature module to query. Valid values:
	//
	// - **waf**: rule protection engine
	//
	// - **dld**: deep learning engine
	//
	// - **tamperproof**: web tamper-proofing
	//
	// - **dlp**: sensitive data leakage prevention
	//
	// - **normalized**: proactive defense
	//
	// - **bot_crawler**: allowed crawlers
	//
	// - **bot_intelligence**: bot threat intelligence
	//
	// - **antifraud**: data risk control
	//
	// - **bot_algorithm**: intelligent algorithm
	//
	// - **bot_wxbb**: app protection
	//
	// - **bot_wxbb_pkg**: version protection in app protection
	//
	// - **ac_cc**: CC security protection
	//
	// - **ac_blacklist**: IP blacklist
	//
	// - **ac_highfreq**: high-frequency web attack blocking in scan protection
	//
	// - **ac_dirscan**: directory traversal protection in scan protection
	//
	// - **ac_scantools**: scan tool blocking in scan protection
	//
	// - **ac_collaborative**: collaborative defense in scan protection
	//
	// - **ac_custom**: custom protection policy
	//
	// > Only one feature module can be specified.
	//
	// This parameter is required.
	//
	// example:
	//
	// waf
	DefenseType *string `json:"DefenseType,omitempty" xml:"DefenseType,omitempty"`
	// The domain name of the website to query.
	//
	// > You can call [DescribeDomainList](https://help.aliyun.com/document_detail/255880.html) to query all domain names that are added to WAF.
	//
	// This parameter is required.
	//
	// example:
	//
	// www.aliyundoc.com
	Domain *string `json:"Domain,omitempty" xml:"Domain,omitempty"`
	// The ID of the WAF instance to query.
	//
	// > You can call [DescribeInstanceInfo](https://help.aliyun.com/document_detail/140857.html) to query the ID of the current WAF instance.
	//
	// This parameter is required.
	//
	// example:
	//
	// waf-cn-zz11sr5****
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
	// For more information about resource groups, refer to [Create a resource group](https://help.aliyun.com/document_detail/94485.html).
	//
	// example:
	//
	// rg-aek2hw7****ftqi
	ResourceGroupId *string `json:"ResourceGroupId,omitempty" xml:"ResourceGroupId,omitempty"`
}

func (s DescribeProtectionModuleStatusRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeProtectionModuleStatusRequest) GoString() string {
	return s.String()
}

func (s *DescribeProtectionModuleStatusRequest) GetDefenseType() *string {
	return s.DefenseType
}

func (s *DescribeProtectionModuleStatusRequest) GetDomain() *string {
	return s.Domain
}

func (s *DescribeProtectionModuleStatusRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *DescribeProtectionModuleStatusRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *DescribeProtectionModuleStatusRequest) GetResourceGroupId() *string {
	return s.ResourceGroupId
}

func (s *DescribeProtectionModuleStatusRequest) SetDefenseType(v string) *DescribeProtectionModuleStatusRequest {
	s.DefenseType = &v
	return s
}

func (s *DescribeProtectionModuleStatusRequest) SetDomain(v string) *DescribeProtectionModuleStatusRequest {
	s.Domain = &v
	return s
}

func (s *DescribeProtectionModuleStatusRequest) SetInstanceId(v string) *DescribeProtectionModuleStatusRequest {
	s.InstanceId = &v
	return s
}

func (s *DescribeProtectionModuleStatusRequest) SetRegionId(v string) *DescribeProtectionModuleStatusRequest {
	s.RegionId = &v
	return s
}

func (s *DescribeProtectionModuleStatusRequest) SetResourceGroupId(v string) *DescribeProtectionModuleStatusRequest {
	s.ResourceGroupId = &v
	return s
}

func (s *DescribeProtectionModuleStatusRequest) Validate() error {
	return dara.Validate(s)
}
