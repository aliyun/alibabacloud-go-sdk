// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateDefenseTemplateRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDefenseScene(v string) *CreateDefenseTemplateRequest
	GetDefenseScene() *string
	SetDefenseSubScene(v string) *CreateDefenseTemplateRequest
	GetDefenseSubScene() *string
	SetDescription(v string) *CreateDefenseTemplateRequest
	GetDescription() *string
	SetDetail(v string) *CreateDefenseTemplateRequest
	GetDetail() *string
	SetDryRun(v bool) *CreateDefenseTemplateRequest
	GetDryRun() *bool
	SetInstanceId(v string) *CreateDefenseTemplateRequest
	GetInstanceId() *string
	SetRegionId(v string) *CreateDefenseTemplateRequest
	GetRegionId() *string
	SetResourceManagerResourceGroupId(v string) *CreateDefenseTemplateRequest
	GetResourceManagerResourceGroupId() *string
	SetTemplateName(v string) *CreateDefenseTemplateRequest
	GetTemplateName() *string
	SetTemplateOrigin(v string) *CreateDefenseTemplateRequest
	GetTemplateOrigin() *string
	SetTemplateStatus(v int32) *CreateDefenseTemplateRequest
	GetTemplateStatus() *int32
	SetTemplateType(v string) *CreateDefenseTemplateRequest
	GetTemplateType() *string
	SetUnbindResourceGroups(v []*string) *CreateDefenseTemplateRequest
	GetUnbindResourceGroups() []*string
	SetUnbindResources(v []*string) *CreateDefenseTemplateRequest
	GetUnbindResources() []*string
}

type CreateDefenseTemplateRequest struct {
	// The protection scenario. For more information, see the **DefenseScene*	- parameter in [CreateDefenseRule](https://help.aliyun.com/document_detail/461421.html).
	//
	// This parameter is required.
	//
	// example:
	//
	// waf_group
	DefenseScene *string `json:"DefenseScene,omitempty" xml:"DefenseScene,omitempty"`
	// The sub-scenario of security protection template. This parameter is required only when security protection scenario (**DefenseScene**) is set to **bot_manager*	- or **apisec_shield**. For other protection scenarios, you do not need to specify this parameter.
	//
	//
	//
	// Valid values when **DefenseScene*	- is set to **bot_manager*	- (Bot Management):
	//
	//
	//
	// - **web**: the Web scenario template
	//
	// - **app**: the App scenario template
	//
	// - **bot_custom_acl**: the advanced custom rule template
	//
	//
	//
	// Valid values when **DefenseScene*	- is set to **apisec_shield*	- (API Security):
	//
	//
	//
	// - **sensimask**: the sensitive data masking template
	//
	// - **swagger**: the API contract validation template
	//
	// example:
	//
	// web
	DefenseSubScene *string `json:"DefenseSubScene,omitempty" xml:"DefenseSubScene,omitempty"`
	// The description of the protection template to create.
	//
	// example:
	//
	// test
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The detailed template information, which is a JSON-formatted string. Different key-value pairs represent different attributes of the protected object. For more information, see the Detail description.
	//
	// > This parameter applies only to the new version of basic protection (**waf_base**) and the new version of bot management (**bot_manager**) protection scenarios. This parameter is required for the new version of bot management (**bot_manager**) protection scenario.
	//
	// example:
	//
	// {"trafficFeature":"{\"global\":0,\"excludeStatus\":1,\"conditions\":[{\"key\":\"URL\",\"opValue\":\"not-contain\",\"values\":\"test\"}]}"}
	Detail *string `json:"Detail,omitempty" xml:"Detail,omitempty"`
	// Specifies whether to enable the dry run mode. If you do not specify this parameter, a normal request is sent. Valid values:
	//
	// - **true**: A dry run request is sent. The system checks whether the request meets the execution conditions without performing the specified operation. If the dry run fails, the corresponding error code is returned. If the dry run succeeds, the error code Defense.Control.DryRunOperation is returned.
	//
	// - **false**: A normal request is sent. The specified operation is performed after the request passes the check.
	//
	// example:
	//
	// false
	DryRun *bool `json:"DryRun,omitempty" xml:"DryRun,omitempty"`
	// The ID of the WAF instance.
	//
	// > You can call [DescribeInstance](https://help.aliyun.com/document_detail/433756.html) to obtain the ID of the current WAF instance.
	//
	// This parameter is required.
	//
	// example:
	//
	// waf_cdnsdf3****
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
	// The ID of the Alibaba Cloud resource group.
	//
	// example:
	//
	// rg-acfm***q
	ResourceManagerResourceGroupId *string `json:"ResourceManagerResourceGroupId,omitempty" xml:"ResourceManagerResourceGroupId,omitempty"`
	// The name of the protection template to create. The name must be 1 to 255 characters in length and can contain Chinese characters, letters, digits, underscores (_), periods (.), and hyphens (-).
	//
	// > Template names must be unique within the same protection scenario (**DefenseScene**).
	//
	// This parameter is required.
	//
	// example:
	//
	// test221
	TemplateName *string `json:"TemplateName,omitempty" xml:"TemplateName,omitempty"`
	// The source of the protection template to create. Set the value to **custom**, which indicates user-defined.
	//
	// This parameter is required.
	//
	// example:
	//
	// custom
	TemplateOrigin *string `json:"TemplateOrigin,omitempty" xml:"TemplateOrigin,omitempty"`
	// The status of the protection template to create. Valid values:
	//
	// - **0**: Disabled.
	//
	// - **1**: Enabled.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1
	TemplateStatus *int32 `json:"TemplateStatus,omitempty" xml:"TemplateStatus,omitempty"`
	// The templatetype of the protection template to create. Valid values:
	//
	// - **user_default**: default protection.
	//
	// - **user_custom**: custom protection.
	//
	// This parameter is required.
	//
	// example:
	//
	// user_default
	TemplateType *string `json:"TemplateType,omitempty" xml:"TemplateType,omitempty"`
	// The protected object groups to unbind when creating a default protection template. Use the format [**"group1","group2",……**].
	//
	// > This parameter takes effect only when creating a **default template*	- (when **TemplateType*	- is set to **user_default**).
	UnbindResourceGroups []*string `json:"UnbindResourceGroups,omitempty" xml:"UnbindResourceGroups,omitempty" type:"Repeated"`
	// The protected objects to unbind when creating a default protection template. Use the format [**"XX1","XX2",……**].
	//
	// > This parameter takes effect only when creating a **default template*	- (when **TemplateType*	- is set to **user_default**).
	UnbindResources []*string `json:"UnbindResources,omitempty" xml:"UnbindResources,omitempty" type:"Repeated"`
}

func (s CreateDefenseTemplateRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateDefenseTemplateRequest) GoString() string {
	return s.String()
}

func (s *CreateDefenseTemplateRequest) GetDefenseScene() *string {
	return s.DefenseScene
}

func (s *CreateDefenseTemplateRequest) GetDefenseSubScene() *string {
	return s.DefenseSubScene
}

func (s *CreateDefenseTemplateRequest) GetDescription() *string {
	return s.Description
}

func (s *CreateDefenseTemplateRequest) GetDetail() *string {
	return s.Detail
}

func (s *CreateDefenseTemplateRequest) GetDryRun() *bool {
	return s.DryRun
}

func (s *CreateDefenseTemplateRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *CreateDefenseTemplateRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *CreateDefenseTemplateRequest) GetResourceManagerResourceGroupId() *string {
	return s.ResourceManagerResourceGroupId
}

func (s *CreateDefenseTemplateRequest) GetTemplateName() *string {
	return s.TemplateName
}

func (s *CreateDefenseTemplateRequest) GetTemplateOrigin() *string {
	return s.TemplateOrigin
}

func (s *CreateDefenseTemplateRequest) GetTemplateStatus() *int32 {
	return s.TemplateStatus
}

func (s *CreateDefenseTemplateRequest) GetTemplateType() *string {
	return s.TemplateType
}

func (s *CreateDefenseTemplateRequest) GetUnbindResourceGroups() []*string {
	return s.UnbindResourceGroups
}

func (s *CreateDefenseTemplateRequest) GetUnbindResources() []*string {
	return s.UnbindResources
}

func (s *CreateDefenseTemplateRequest) SetDefenseScene(v string) *CreateDefenseTemplateRequest {
	s.DefenseScene = &v
	return s
}

func (s *CreateDefenseTemplateRequest) SetDefenseSubScene(v string) *CreateDefenseTemplateRequest {
	s.DefenseSubScene = &v
	return s
}

func (s *CreateDefenseTemplateRequest) SetDescription(v string) *CreateDefenseTemplateRequest {
	s.Description = &v
	return s
}

func (s *CreateDefenseTemplateRequest) SetDetail(v string) *CreateDefenseTemplateRequest {
	s.Detail = &v
	return s
}

func (s *CreateDefenseTemplateRequest) SetDryRun(v bool) *CreateDefenseTemplateRequest {
	s.DryRun = &v
	return s
}

func (s *CreateDefenseTemplateRequest) SetInstanceId(v string) *CreateDefenseTemplateRequest {
	s.InstanceId = &v
	return s
}

func (s *CreateDefenseTemplateRequest) SetRegionId(v string) *CreateDefenseTemplateRequest {
	s.RegionId = &v
	return s
}

func (s *CreateDefenseTemplateRequest) SetResourceManagerResourceGroupId(v string) *CreateDefenseTemplateRequest {
	s.ResourceManagerResourceGroupId = &v
	return s
}

func (s *CreateDefenseTemplateRequest) SetTemplateName(v string) *CreateDefenseTemplateRequest {
	s.TemplateName = &v
	return s
}

func (s *CreateDefenseTemplateRequest) SetTemplateOrigin(v string) *CreateDefenseTemplateRequest {
	s.TemplateOrigin = &v
	return s
}

func (s *CreateDefenseTemplateRequest) SetTemplateStatus(v int32) *CreateDefenseTemplateRequest {
	s.TemplateStatus = &v
	return s
}

func (s *CreateDefenseTemplateRequest) SetTemplateType(v string) *CreateDefenseTemplateRequest {
	s.TemplateType = &v
	return s
}

func (s *CreateDefenseTemplateRequest) SetUnbindResourceGroups(v []*string) *CreateDefenseTemplateRequest {
	s.UnbindResourceGroups = v
	return s
}

func (s *CreateDefenseTemplateRequest) SetUnbindResources(v []*string) *CreateDefenseTemplateRequest {
	s.UnbindResources = v
	return s
}

func (s *CreateDefenseTemplateRequest) Validate() error {
	return dara.Validate(s)
}
