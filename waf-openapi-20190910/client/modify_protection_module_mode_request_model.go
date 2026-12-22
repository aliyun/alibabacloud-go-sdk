// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyProtectionModuleModeRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDefenseType(v string) *ModifyProtectionModuleModeRequest
	GetDefenseType() *string
	SetDomain(v string) *ModifyProtectionModuleModeRequest
	GetDomain() *string
	SetInstanceId(v string) *ModifyProtectionModuleModeRequest
	GetInstanceId() *string
	SetMode(v int32) *ModifyProtectionModuleModeRequest
	GetMode() *int32
	SetRegionId(v string) *ModifyProtectionModuleModeRequest
	GetRegionId() *string
	SetResourceGroupId(v string) *ModifyProtectionModuleModeRequest
	GetResourceGroupId() *string
}

type ModifyProtectionModuleModeRequest struct {
	// The protection module. Valid values:
	//
	// - **waf**: RegEx protection engine
	//
	// - **dld**: big data deep learning engine
	//
	// - **ac_cc**: CC attack protection
	//
	// - **antifraud**: data risk control
	//
	// - **normalized**: proactive defense.
	//
	// This parameter is required.
	//
	// example:
	//
	// waf
	DefenseType *string `json:"DefenseType,omitempty" xml:"DefenseType,omitempty"`
	// The domain name that has been added to WAF.
	//
	// This parameter is required.
	//
	// example:
	//
	// www.example.com
	Domain *string `json:"Domain,omitempty" xml:"Domain,omitempty"`
	// The ID of the WAF instance.
	//
	// > You can call the [DescribeInstanceInfo](https://help.aliyun.com/document_detail/140857.html) operation to query the ID of the current WAF instance.
	//
	// This parameter is required.
	//
	// example:
	//
	// waf_elasticity-cn-0xldbqt****
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// The protection mode.
	//
	// > The meaning of the **Mode*	- value varies depending on the specified protection module (**DefenseType**).
	//
	// - RegEx protection engine (**waf**)
	//
	//     - **0**: Block mode.
	//
	//     - **1**: Warn mode.
	//
	// - Big data deep learning engine (**dld**)
	//
	//     - **0**: Warn mode.
	//
	//     - **1**: Block mode.
	//
	// - CC attack protection (**ac_cc**)
	//
	//     - **0**: Protection mode.
	//
	//     - **1**: Protection-emergency mode.
	//
	// - Data risk control (**antifraud**)
	//
	//     - **0**: Warn mode.
	//
	//     - **1**: Block mode.
	//
	//     - **2**: Strict block mode.
	//
	// - Proactive defense (**normalized**)
	//
	//     - **1**: Block mode.
	//
	//     - **0**: Warn mode.
	//
	// This parameter is required.
	//
	// example:
	//
	// 0
	Mode *int32 `json:"Mode,omitempty" xml:"Mode,omitempty"`
	// The region where the WAF instance is deployed. Valid values:
	//
	// - **cn-hangzhou**: Chinese mainland.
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
}

func (s ModifyProtectionModuleModeRequest) String() string {
	return dara.Prettify(s)
}

func (s ModifyProtectionModuleModeRequest) GoString() string {
	return s.String()
}

func (s *ModifyProtectionModuleModeRequest) GetDefenseType() *string {
	return s.DefenseType
}

func (s *ModifyProtectionModuleModeRequest) GetDomain() *string {
	return s.Domain
}

func (s *ModifyProtectionModuleModeRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *ModifyProtectionModuleModeRequest) GetMode() *int32 {
	return s.Mode
}

func (s *ModifyProtectionModuleModeRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *ModifyProtectionModuleModeRequest) GetResourceGroupId() *string {
	return s.ResourceGroupId
}

func (s *ModifyProtectionModuleModeRequest) SetDefenseType(v string) *ModifyProtectionModuleModeRequest {
	s.DefenseType = &v
	return s
}

func (s *ModifyProtectionModuleModeRequest) SetDomain(v string) *ModifyProtectionModuleModeRequest {
	s.Domain = &v
	return s
}

func (s *ModifyProtectionModuleModeRequest) SetInstanceId(v string) *ModifyProtectionModuleModeRequest {
	s.InstanceId = &v
	return s
}

func (s *ModifyProtectionModuleModeRequest) SetMode(v int32) *ModifyProtectionModuleModeRequest {
	s.Mode = &v
	return s
}

func (s *ModifyProtectionModuleModeRequest) SetRegionId(v string) *ModifyProtectionModuleModeRequest {
	s.RegionId = &v
	return s
}

func (s *ModifyProtectionModuleModeRequest) SetResourceGroupId(v string) *ModifyProtectionModuleModeRequest {
	s.ResourceGroupId = &v
	return s
}

func (s *ModifyProtectionModuleModeRequest) Validate() error {
	return dara.Validate(s)
}
