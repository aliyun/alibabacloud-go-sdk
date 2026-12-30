// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyDefenseRuleStatusRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClientToken(v string) *ModifyDefenseRuleStatusRequest
	GetClientToken() *string
	SetDefenseType(v string) *ModifyDefenseRuleStatusRequest
	GetDefenseType() *string
	SetDryRun(v bool) *ModifyDefenseRuleStatusRequest
	GetDryRun() *bool
	SetInstanceId(v string) *ModifyDefenseRuleStatusRequest
	GetInstanceId() *string
	SetRegionId(v string) *ModifyDefenseRuleStatusRequest
	GetRegionId() *string
	SetResource(v string) *ModifyDefenseRuleStatusRequest
	GetResource() *string
	SetResourceManagerResourceGroupId(v string) *ModifyDefenseRuleStatusRequest
	GetResourceManagerResourceGroupId() *string
	SetResourceType(v string) *ModifyDefenseRuleStatusRequest
	GetResourceType() *string
	SetRuleId(v int64) *ModifyDefenseRuleStatusRequest
	GetRuleId() *int64
	SetRuleStatus(v int32) *ModifyDefenseRuleStatusRequest
	GetRuleStatus() *int32
	SetTemplateId(v int64) *ModifyDefenseRuleStatusRequest
	GetTemplateId() *int64
}

type ModifyDefenseRuleStatusRequest struct {
	// The client token that is used to ensure the idempotence of the request. If you do not specify this parameter, idempotence is not verified. You can use the client to generate the value, but you must ensure that it is unique among different requests. We recommend that you use a UUID. The token must be 1 to 64 characters in length, and can contain only letters, digits, and hyphens (-). It is case-sensitive.
	//
	// - When you retry a request, use the same **ClientToken*	- and keep other business request parameters unchanged.
	//
	// - Within the idempotence validity period, if the original request has been successfully executed, a repeated request returns the business result of the original request.
	//
	// - If the original request is being processed, the **IdempotentRequestInProgress*	- error is returned. Try again later.
	//
	// - If you use the same **ClientToken*	- but specify different business request parameters, the **IdempotentParameterMismatch*	- error is returned.
	//
	// - The idempotence record of a successful request is valid for **10*	- minutes. After the validity period expires, a repeated request may be executed again.
	//
	// example:
	//
	// 123e4567-e89b-12d3-a456-426614174000
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// The type of the protection rule.
	//
	// example:
	//
	// template
	DefenseType *string `json:"DefenseType,omitempty" xml:"DefenseType,omitempty"`
	// Specifies whether to enable the dry run mode. If you do not specify this parameter, a normal request is sent. Valid values:
	//
	// - **true**: Sends a dry run request. The system only checks whether the request meets the execution conditions and does not perform the operation specified by the request. If the dry run fails, the corresponding error code is returned. If the dry run succeeds, the Defense.Control.DryRunOperation error code is returned.
	//
	// - **false**: Sends a normal request. If the check succeeds, the operation specified by the request is performed.
	//
	// example:
	//
	// false
	DryRun *bool `json:"DryRun,omitempty" xml:"DryRun,omitempty"`
	// Instance ID of the WAF instance.
	//
	// > You can call the [DescribeInstance](https://help.aliyun.com/document_detail/433756.html) operation to query instance ID of the current WAF instance.
	//
	// This parameter is required.
	//
	// example:
	//
	// waf_cdnsdf3****
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// The region where the WAF instance resides. Valid values:
	//
	// - **cn-hangzhou**: The Chinese mainland.
	//
	// - **ap-southeast-1**: Outside the Chinese mainland.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The protected object or protected group. This parameter is used for protection rules whose **DefenseType*	- is **resource**. Specify the name of the protected object or protected group based on **ResourceType**.
	//
	// example:
	//
	// resource-api-example
	Resource *string `json:"Resource,omitempty" xml:"Resource,omitempty"`
	// The ID of the Alibaba Cloud resource group.
	//
	// example:
	//
	// rg-acfm***q
	ResourceManagerResourceGroupId *string `json:"ResourceManagerResourceGroupId,omitempty" xml:"ResourceManagerResourceGroupId,omitempty"`
	// The type of the protected target. This parameter is applicable to rules whose **DefenseType*	- is **resource**. Valid values:
	//
	// - **single (default)**: A single protected object.
	//
	// - **group**: A protected group.
	//
	// example:
	//
	// single
	ResourceType *string `json:"ResourceType,omitempty" xml:"ResourceType,omitempty"`
	// The ID of the protection rule to be modified.
	//
	// > You can call the [DescribeDefenseRules](https://help.aliyun.com/document_detail/461426.html) operation to query the ID of the protection rule. You can create a protection rule by calling the [CreateDefenseRule](https://help.aliyun.com/document_detail/461421.html) operation.
	//
	// This parameter is required.
	//
	// example:
	//
	// 20002615
	RuleId *int64 `json:"RuleId,omitempty" xml:"RuleId,omitempty"`
	// The target status of the protection rule. Valid values:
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
	RuleStatus *int32 `json:"RuleStatus,omitempty" xml:"RuleStatus,omitempty"`
	// The ID of the protection rule template.
	//
	// example:
	//
	// 7239
	TemplateId *int64 `json:"TemplateId,omitempty" xml:"TemplateId,omitempty"`
}

func (s ModifyDefenseRuleStatusRequest) String() string {
	return dara.Prettify(s)
}

func (s ModifyDefenseRuleStatusRequest) GoString() string {
	return s.String()
}

func (s *ModifyDefenseRuleStatusRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *ModifyDefenseRuleStatusRequest) GetDefenseType() *string {
	return s.DefenseType
}

func (s *ModifyDefenseRuleStatusRequest) GetDryRun() *bool {
	return s.DryRun
}

func (s *ModifyDefenseRuleStatusRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *ModifyDefenseRuleStatusRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *ModifyDefenseRuleStatusRequest) GetResource() *string {
	return s.Resource
}

func (s *ModifyDefenseRuleStatusRequest) GetResourceManagerResourceGroupId() *string {
	return s.ResourceManagerResourceGroupId
}

func (s *ModifyDefenseRuleStatusRequest) GetResourceType() *string {
	return s.ResourceType
}

func (s *ModifyDefenseRuleStatusRequest) GetRuleId() *int64 {
	return s.RuleId
}

func (s *ModifyDefenseRuleStatusRequest) GetRuleStatus() *int32 {
	return s.RuleStatus
}

func (s *ModifyDefenseRuleStatusRequest) GetTemplateId() *int64 {
	return s.TemplateId
}

func (s *ModifyDefenseRuleStatusRequest) SetClientToken(v string) *ModifyDefenseRuleStatusRequest {
	s.ClientToken = &v
	return s
}

func (s *ModifyDefenseRuleStatusRequest) SetDefenseType(v string) *ModifyDefenseRuleStatusRequest {
	s.DefenseType = &v
	return s
}

func (s *ModifyDefenseRuleStatusRequest) SetDryRun(v bool) *ModifyDefenseRuleStatusRequest {
	s.DryRun = &v
	return s
}

func (s *ModifyDefenseRuleStatusRequest) SetInstanceId(v string) *ModifyDefenseRuleStatusRequest {
	s.InstanceId = &v
	return s
}

func (s *ModifyDefenseRuleStatusRequest) SetRegionId(v string) *ModifyDefenseRuleStatusRequest {
	s.RegionId = &v
	return s
}

func (s *ModifyDefenseRuleStatusRequest) SetResource(v string) *ModifyDefenseRuleStatusRequest {
	s.Resource = &v
	return s
}

func (s *ModifyDefenseRuleStatusRequest) SetResourceManagerResourceGroupId(v string) *ModifyDefenseRuleStatusRequest {
	s.ResourceManagerResourceGroupId = &v
	return s
}

func (s *ModifyDefenseRuleStatusRequest) SetResourceType(v string) *ModifyDefenseRuleStatusRequest {
	s.ResourceType = &v
	return s
}

func (s *ModifyDefenseRuleStatusRequest) SetRuleId(v int64) *ModifyDefenseRuleStatusRequest {
	s.RuleId = &v
	return s
}

func (s *ModifyDefenseRuleStatusRequest) SetRuleStatus(v int32) *ModifyDefenseRuleStatusRequest {
	s.RuleStatus = &v
	return s
}

func (s *ModifyDefenseRuleStatusRequest) SetTemplateId(v int64) *ModifyDefenseRuleStatusRequest {
	s.TemplateId = &v
	return s
}

func (s *ModifyDefenseRuleStatusRequest) Validate() error {
	return dara.Validate(s)
}
