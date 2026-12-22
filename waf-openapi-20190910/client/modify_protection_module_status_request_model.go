// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyProtectionModuleStatusRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDefenseType(v string) *ModifyProtectionModuleStatusRequest
	GetDefenseType() *string
	SetDomain(v string) *ModifyProtectionModuleStatusRequest
	GetDomain() *string
	SetInstanceId(v string) *ModifyProtectionModuleStatusRequest
	GetInstanceId() *string
	SetModuleStatus(v int32) *ModifyProtectionModuleStatusRequest
	GetModuleStatus() *int32
	SetRegionId(v string) *ModifyProtectionModuleStatusRequest
	GetRegionId() *string
	SetResourceGroupId(v string) *ModifyProtectionModuleStatusRequest
	GetResourceGroupId() *string
}

type ModifyProtectionModuleStatusRequest struct {
	// The WAF protection feature module. Valid values:
	//
	// - **waf**: the rule protection engine
	//
	// - **dld**: the depth learning engine
	//
	// - **tamperproof**: web tamper-proofing
	//
	// - **dlp**: sensitive information leakage prevention
	//
	// - **normalized**: proactive defense
	//
	// - **bot_crawler**: allowed crawlers
	//
	// - **bot_intelligence**: crawler threat intelligence
	//
	// - **antifraud**: data risk control
	//
	// - **bot_algorithm**: intelligent algorithms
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
	// > You can configure only one feature module.
	//
	// This parameter is required.
	//
	// example:
	//
	// waf
	DefenseType *string `json:"DefenseType,omitempty" xml:"DefenseType,omitempty"`
	// The domain name of the website.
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
	// waf-cn-zz11sr5****
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// The status of the protection feature module. Valid values:
	//
	// - **0**: disables the feature module
	//
	// - **1**: enables the feature module
	//
	// This parameter is required.
	//
	// example:
	//
	// 1
	ModuleStatus *int32 `json:"ModuleStatus,omitempty" xml:"ModuleStatus,omitempty"`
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
	// rg-aekztsixucs****
	ResourceGroupId *string `json:"ResourceGroupId,omitempty" xml:"ResourceGroupId,omitempty"`
}

func (s ModifyProtectionModuleStatusRequest) String() string {
	return dara.Prettify(s)
}

func (s ModifyProtectionModuleStatusRequest) GoString() string {
	return s.String()
}

func (s *ModifyProtectionModuleStatusRequest) GetDefenseType() *string {
	return s.DefenseType
}

func (s *ModifyProtectionModuleStatusRequest) GetDomain() *string {
	return s.Domain
}

func (s *ModifyProtectionModuleStatusRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *ModifyProtectionModuleStatusRequest) GetModuleStatus() *int32 {
	return s.ModuleStatus
}

func (s *ModifyProtectionModuleStatusRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *ModifyProtectionModuleStatusRequest) GetResourceGroupId() *string {
	return s.ResourceGroupId
}

func (s *ModifyProtectionModuleStatusRequest) SetDefenseType(v string) *ModifyProtectionModuleStatusRequest {
	s.DefenseType = &v
	return s
}

func (s *ModifyProtectionModuleStatusRequest) SetDomain(v string) *ModifyProtectionModuleStatusRequest {
	s.Domain = &v
	return s
}

func (s *ModifyProtectionModuleStatusRequest) SetInstanceId(v string) *ModifyProtectionModuleStatusRequest {
	s.InstanceId = &v
	return s
}

func (s *ModifyProtectionModuleStatusRequest) SetModuleStatus(v int32) *ModifyProtectionModuleStatusRequest {
	s.ModuleStatus = &v
	return s
}

func (s *ModifyProtectionModuleStatusRequest) SetRegionId(v string) *ModifyProtectionModuleStatusRequest {
	s.RegionId = &v
	return s
}

func (s *ModifyProtectionModuleStatusRequest) SetResourceGroupId(v string) *ModifyProtectionModuleStatusRequest {
	s.ResourceGroupId = &v
	return s
}

func (s *ModifyProtectionModuleStatusRequest) Validate() error {
	return dara.Validate(s)
}
