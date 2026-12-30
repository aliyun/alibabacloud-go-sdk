// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateDefenseTemplateRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClientToken(v string) *CreateDefenseTemplateRequest
	GetClientToken() *string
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
	// The client token that is used to ensure the idempotence of the request. If you do not specify this parameter, idempotence is not verified. You can use the client to generate the value, and you must ensure that the value is unique among different requests. Use a UUID. The token must be 1 to 64 characters in length, and can contain only English letters, digits, and hyphens (-). The token is case-sensitive.
	//
	// - When you retry a request, use the same **ClientToken*	- and keep other business request parameters unchanged.
	//
	// - Within the idempotence validity period, if the original request is successfully executed, a repeated request returns the business result of the original request.
	//
	// - If the original request is being processed, the **IdempotentRequestInProgress*	- error is returned. Try again later.
	//
	// - If you use the same **ClientToken*	- but different business request parameters, the **IdempotentParameterMismatch*	- error is returned.
	//
	// - The idempotence record of a successful request is valid for **10*	- minutes. A repeated request may be re-executed after the validity period expires.
	//
	// example:
	//
	// 123e4567-e89b-12d3-a456-426614174000
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// The protection scenario. For more information, see the **DefenseScene*	- parameter in [CreateDefenseRule](https://help.aliyun.com/document_detail/461421.html).
	//
	// This parameter is required.
	//
	// example:
	//
	// waf_group
	DefenseScene *string `json:"DefenseScene,omitempty" xml:"DefenseScene,omitempty"`
	// The sub-scenario of security protection template. This parameter is required only when security protection scenario (**DefenseScene**) is **bot_manager*	- or **apisec_shield**. You do not need to specify this parameter for other protection scenarios.
	//
	//
	//
	// When **DefenseScene*	- is set to **bot_manager*	- (Bot Management), valid values:
	//
	//
	//
	// - **web**: web scenario template.
	//
	// - **app**: app scenario template.
	//
	// - **bot_custom_acl**: advanced custom rule template.
	//
	//
	//
	// When **DefenseScene*	- is set to **apisec_shield*	- (API Security Shield), valid values:
	//
	//
	//
	// - **sensimask**: sensitive data masking template.
	//
	// - **swagger**: API contract validation template.
	//
	// example:
	//
	// web
	DefenseSubScene *string `json:"DefenseSubScene,omitempty" xml:"DefenseSubScene,omitempty"`
	// The description of the protection template to be created.
	//
	// example:
	//
	// test
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The detailed template information. The value is a JSON string. Different key-value pairs indicate different attributes of the protected object. For more information, see the Detail parameter description.
	//
	// > This parameter applies only to the new basic protection (**waf_base**) and new Bot Management (**bot_manager**) scenarios. This parameter is required for the new Bot Management (**bot_manager**) scenario.
	//
	// example:
	//
	// {"trafficFeature":"{\"global\":0,\"excludeStatus\":1,\"conditions\":[{\"key\":\"URL\",\"opValue\":\"not-contain\",\"values\":\"test\"}]}"}
	Detail *string `json:"Detail,omitempty" xml:"Detail,omitempty"`
	// Specifies whether to enable the dry run mode. If you do not specify this parameter, a normal request is initiated. Valid values:
	//
	// - **true**: A dry run request is initiated to check whether the request meets the execution conditions without performing the specified operation. If the dry run fails, the corresponding error code is returned. If the dry run succeeds, the error code Defense.Control.DryRunOperation is returned.
	//
	// - **false**: A normal request is initiated. The specified operation is performed after the check succeeds.
	//
	// example:
	//
	// false
	DryRun *bool `json:"DryRun,omitempty" xml:"DryRun,omitempty"`
	// The ID of the WAF instance.
	//
	// > You can call the [DescribeInstance](https://help.aliyun.com/document_detail/433756.html) operation to query the ID of the WAF instance.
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
	// The name of the protection template to be created. The name must be 1 to 255 characters in length, and can contain Chinese characters, English letters, digits, underscores (_), periods (.), and hyphens (-).
	//
	// > Template names for the same protection scenario (**DefenseScene**) must be unique.
	//
	// This parameter is required.
	//
	// example:
	//
	// test221
	TemplateName *string `json:"TemplateName,omitempty" xml:"TemplateName,omitempty"`
	// The source of the protection template to be created. Set the value to **custom**, which indicates user-defined.
	//
	// This parameter is required.
	//
	// example:
	//
	// custom
	TemplateOrigin *string `json:"TemplateOrigin,omitempty" xml:"TemplateOrigin,omitempty"`
	// The status of the protection template to be created. Valid values:
	//
	// - **0**: disabled.
	//
	// - **1**: enabled.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1
	TemplateStatus *int32 `json:"TemplateStatus,omitempty" xml:"TemplateStatus,omitempty"`
	// The type of the protection template to be created. Valid values:
	//
	// - **user_default**: user default protection.
	//
	// - **user_custom**: user custom protection.
	//
	// This parameter is required.
	//
	// example:
	//
	// user_default
	TemplateType *string `json:"TemplateType,omitempty" xml:"TemplateType,omitempty"`
	// The protected object groups to be unbound when you create a default protection template. Use the [**"group1","group2",...**] format.
	//
	// > This parameter takes effect only when you create a **default template*	- (set **TemplateType*	- to **user_default**).
	UnbindResourceGroups []*string `json:"UnbindResourceGroups,omitempty" xml:"UnbindResourceGroups,omitempty" type:"Repeated"`
	// The protected objects to be unbound when you create a default protection template. Use the [**"XX1","XX2",...**] format.
	//
	// > This parameter takes effect only when you create a **default template*	- (set **TemplateType*	- to **user_default**).
	UnbindResources []*string `json:"UnbindResources,omitempty" xml:"UnbindResources,omitempty" type:"Repeated"`
}

func (s CreateDefenseTemplateRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateDefenseTemplateRequest) GoString() string {
	return s.String()
}

func (s *CreateDefenseTemplateRequest) GetClientToken() *string {
	return s.ClientToken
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

func (s *CreateDefenseTemplateRequest) SetClientToken(v string) *CreateDefenseTemplateRequest {
	s.ClientToken = &v
	return s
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
