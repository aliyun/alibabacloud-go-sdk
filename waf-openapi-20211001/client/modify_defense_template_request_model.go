// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyDefenseTemplateRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClientToken(v string) *ModifyDefenseTemplateRequest
	GetClientToken() *string
	SetDescription(v string) *ModifyDefenseTemplateRequest
	GetDescription() *string
	SetDetail(v string) *ModifyDefenseTemplateRequest
	GetDetail() *string
	SetDryRun(v bool) *ModifyDefenseTemplateRequest
	GetDryRun() *bool
	SetInstanceId(v string) *ModifyDefenseTemplateRequest
	GetInstanceId() *string
	SetRegionId(v string) *ModifyDefenseTemplateRequest
	GetRegionId() *string
	SetResourceManagerResourceGroupId(v string) *ModifyDefenseTemplateRequest
	GetResourceManagerResourceGroupId() *string
	SetTemplateId(v int64) *ModifyDefenseTemplateRequest
	GetTemplateId() *int64
	SetTemplateName(v string) *ModifyDefenseTemplateRequest
	GetTemplateName() *string
}

type ModifyDefenseTemplateRequest struct {
	// The client token that is used to ensure the idempotence of the request. You can use the client to generate the value, and you must ensure that the value is unique among different requests. Use a UUID. The client token must be 1 to 64 characters in length, and can contain only English letters, digits, and hyphens (-). It is case-sensitive.
	//
	// - When you retry a request, use the same **ClientToken*	- and keep other business request parameters unchanged.
	//
	// - Within the idempotence validity period, if the original request has been successfully executed, a repeated request returns the business result of the original request.
	//
	// - If the original request is being processed, the **IdempotentRequestInProgress*	- error is returned. Try again later.
	//
	// - If you use the same ClientToken but the business request parameters are different, the **IdempotentParameterMismatch*	- error is returned.
	//
	// - The idempotence record of a successful request is valid for **10*	- minutes. After the validity period expires, repeated requests may be executed again.
	//
	// - If you do not specify this parameter, idempotence check is not performed.
	//
	// example:
	//
	// 123e4567-e89b-12d3-a456-426614174000
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// The description of the protection template to be modified.
	//
	// example:
	//
	// test
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The detailed template information. For more information, see the Detail parameter in [CreateDefenseTemplate](https://help.aliyun.com/document_detail/461613.html).
	//
	// example:
	//
	// {"trafficFeature":"{\"global\":0,\"excludeStatus\":1,\"conditions\":[{\"key\":\"URL\",\"opValue\":\"not-contain\",\"values\":\"test\"}]}"}
	Detail *string `json:"Detail,omitempty" xml:"Detail,omitempty"`
	// Specifies whether to enable the dry run mode. If you do not specify this parameter, a normal request is initiated. Valid values:
	//
	// - **true**: initiates a dry run request to check whether the request meets the execution conditions without performing the specified operations. If the dry run fails, the corresponding error code is returned. If the dry run succeeds, the Defense.Control.DryRunOperation error code is returned.
	//
	// - **false**: initiates a normal request. If the check succeeds, the specified operations are performed.
	//
	// example:
	//
	// false
	DryRun *bool `json:"DryRun,omitempty" xml:"DryRun,omitempty"`
	// The ID of the WAF instance.
	//
	// > You can call the [DescribeInstance](https://help.aliyun.com/document_detail/433756.html) operation to query the ID of the current WAF instance.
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
	// The ID of the protection template to be modified.
	//
	// This parameter is required.
	//
	// example:
	//
	// 7392
	TemplateId *int64 `json:"TemplateId,omitempty" xml:"TemplateId,omitempty"`
	// The name of the protection template to be modified. The name must be 1 to 255 characters in length, and can contain Chinese characters, English letters, digits, underscores (_), periods (.), and hyphens (-).
	//
	// > The names of templates for the same protection scenario (**DefenseScene**) must be unique.
	//
	// This parameter is required.
	//
	// example:
	//
	// test
	TemplateName *string `json:"TemplateName,omitempty" xml:"TemplateName,omitempty"`
}

func (s ModifyDefenseTemplateRequest) String() string {
	return dara.Prettify(s)
}

func (s ModifyDefenseTemplateRequest) GoString() string {
	return s.String()
}

func (s *ModifyDefenseTemplateRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *ModifyDefenseTemplateRequest) GetDescription() *string {
	return s.Description
}

func (s *ModifyDefenseTemplateRequest) GetDetail() *string {
	return s.Detail
}

func (s *ModifyDefenseTemplateRequest) GetDryRun() *bool {
	return s.DryRun
}

func (s *ModifyDefenseTemplateRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *ModifyDefenseTemplateRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *ModifyDefenseTemplateRequest) GetResourceManagerResourceGroupId() *string {
	return s.ResourceManagerResourceGroupId
}

func (s *ModifyDefenseTemplateRequest) GetTemplateId() *int64 {
	return s.TemplateId
}

func (s *ModifyDefenseTemplateRequest) GetTemplateName() *string {
	return s.TemplateName
}

func (s *ModifyDefenseTemplateRequest) SetClientToken(v string) *ModifyDefenseTemplateRequest {
	s.ClientToken = &v
	return s
}

func (s *ModifyDefenseTemplateRequest) SetDescription(v string) *ModifyDefenseTemplateRequest {
	s.Description = &v
	return s
}

func (s *ModifyDefenseTemplateRequest) SetDetail(v string) *ModifyDefenseTemplateRequest {
	s.Detail = &v
	return s
}

func (s *ModifyDefenseTemplateRequest) SetDryRun(v bool) *ModifyDefenseTemplateRequest {
	s.DryRun = &v
	return s
}

func (s *ModifyDefenseTemplateRequest) SetInstanceId(v string) *ModifyDefenseTemplateRequest {
	s.InstanceId = &v
	return s
}

func (s *ModifyDefenseTemplateRequest) SetRegionId(v string) *ModifyDefenseTemplateRequest {
	s.RegionId = &v
	return s
}

func (s *ModifyDefenseTemplateRequest) SetResourceManagerResourceGroupId(v string) *ModifyDefenseTemplateRequest {
	s.ResourceManagerResourceGroupId = &v
	return s
}

func (s *ModifyDefenseTemplateRequest) SetTemplateId(v int64) *ModifyDefenseTemplateRequest {
	s.TemplateId = &v
	return s
}

func (s *ModifyDefenseTemplateRequest) SetTemplateName(v string) *ModifyDefenseTemplateRequest {
	s.TemplateName = &v
	return s
}

func (s *ModifyDefenseTemplateRequest) Validate() error {
	return dara.Validate(s)
}
