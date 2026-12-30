// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCopyDefenseTemplateRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClientToken(v string) *CopyDefenseTemplateRequest
	GetClientToken() *string
	SetDryRun(v bool) *CopyDefenseTemplateRequest
	GetDryRun() *bool
	SetInstanceId(v string) *CopyDefenseTemplateRequest
	GetInstanceId() *string
	SetRegionId(v string) *CopyDefenseTemplateRequest
	GetRegionId() *string
	SetResourceManagerResourceGroupId(v string) *CopyDefenseTemplateRequest
	GetResourceManagerResourceGroupId() *string
	SetTemplateId(v int64) *CopyDefenseTemplateRequest
	GetTemplateId() *int64
}

type CopyDefenseTemplateRequest struct {
	// The client token that is used to ensure the idempotence of the request. If you do not specify this parameter, idempotence is not verified. The client generates the token value and ensures that it is unique across different requests. We recommend that you use a UUID. The token must be 1 to 64 characters in length and can contain only letters, digits, and hyphens (-). The token is case-sensitive.
	//
	// - When you retry a request, use the same **ClientToken*	- and keep other business request parameters unchanged.
	//
	// - Within the idempotence validity period, if the original request was successfully executed, a repeated request returns the business result of the original request.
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
	// Specifies whether to enable the dry run mode. If you do not specify this parameter, a normal request is initiated. Valid values:
	//
	// - **true**: A dry run request is initiated. The system only checks whether the request meets the execution conditions and does not perform the specified operation. If the dry run fails, the corresponding error code is returned. If the dry run succeeds, the Defense.Control.DryRunOperation error code is returned.
	//
	// - **false**: A normal request is initiated. If the check succeeds, the specified operation is performed.
	//
	// example:
	//
	// false
	DryRun *bool `json:"DryRun,omitempty" xml:"DryRun,omitempty"`
	// The ID of the WAF instance.
	//
	// > You can call [DescribeInstance](https://help.aliyun.com/document_detail/433756.html) to view the ID of the current WAF instance.
	//
	// This parameter is required.
	//
	// example:
	//
	// waf_v2_public_cn-lbj****x10g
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
	// The ID of the protection rule template to copy.
	//
	// This parameter is required.
	//
	// example:
	//
	// 12345
	TemplateId *int64 `json:"TemplateId,omitempty" xml:"TemplateId,omitempty"`
}

func (s CopyDefenseTemplateRequest) String() string {
	return dara.Prettify(s)
}

func (s CopyDefenseTemplateRequest) GoString() string {
	return s.String()
}

func (s *CopyDefenseTemplateRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *CopyDefenseTemplateRequest) GetDryRun() *bool {
	return s.DryRun
}

func (s *CopyDefenseTemplateRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *CopyDefenseTemplateRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *CopyDefenseTemplateRequest) GetResourceManagerResourceGroupId() *string {
	return s.ResourceManagerResourceGroupId
}

func (s *CopyDefenseTemplateRequest) GetTemplateId() *int64 {
	return s.TemplateId
}

func (s *CopyDefenseTemplateRequest) SetClientToken(v string) *CopyDefenseTemplateRequest {
	s.ClientToken = &v
	return s
}

func (s *CopyDefenseTemplateRequest) SetDryRun(v bool) *CopyDefenseTemplateRequest {
	s.DryRun = &v
	return s
}

func (s *CopyDefenseTemplateRequest) SetInstanceId(v string) *CopyDefenseTemplateRequest {
	s.InstanceId = &v
	return s
}

func (s *CopyDefenseTemplateRequest) SetRegionId(v string) *CopyDefenseTemplateRequest {
	s.RegionId = &v
	return s
}

func (s *CopyDefenseTemplateRequest) SetResourceManagerResourceGroupId(v string) *CopyDefenseTemplateRequest {
	s.ResourceManagerResourceGroupId = &v
	return s
}

func (s *CopyDefenseTemplateRequest) SetTemplateId(v int64) *CopyDefenseTemplateRequest {
	s.TemplateId = &v
	return s
}

func (s *CopyDefenseTemplateRequest) Validate() error {
	return dara.Validate(s)
}
