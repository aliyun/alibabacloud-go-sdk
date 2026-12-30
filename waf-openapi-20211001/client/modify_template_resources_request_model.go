// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyTemplateResourcesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBindAssets(v []*string) *ModifyTemplateResourcesRequest
	GetBindAssets() []*string
	SetBindResourceGroups(v []*string) *ModifyTemplateResourcesRequest
	GetBindResourceGroups() []*string
	SetBindResources(v []*string) *ModifyTemplateResourcesRequest
	GetBindResources() []*string
	SetClientToken(v string) *ModifyTemplateResourcesRequest
	GetClientToken() *string
	SetDryRun(v bool) *ModifyTemplateResourcesRequest
	GetDryRun() *bool
	SetInstanceId(v string) *ModifyTemplateResourcesRequest
	GetInstanceId() *string
	SetRegionId(v string) *ModifyTemplateResourcesRequest
	GetRegionId() *string
	SetResourceManagerResourceGroupId(v string) *ModifyTemplateResourcesRequest
	GetResourceManagerResourceGroupId() *string
	SetTemplateId(v int64) *ModifyTemplateResourcesRequest
	GetTemplateId() *int64
	SetUnbindAssets(v []*string) *ModifyTemplateResourcesRequest
	GetUnbindAssets() []*string
	SetUnbindResourceGroups(v []*string) *ModifyTemplateResourcesRequest
	GetUnbindResourceGroups() []*string
	SetUnbindResources(v []*string) *ModifyTemplateResourcesRequest
	GetUnbindResources() []*string
}

type ModifyTemplateResourcesRequest struct {
	// The IDs of the protection assets to bind. Specify the value in the ["XX1","XX2",...] format.
	BindAssets []*string `json:"BindAssets,omitempty" xml:"BindAssets,omitempty" type:"Repeated"`
	// The protection object groups to bind. Specify the value in the [**"group1","group2",...**] format.
	BindResourceGroups []*string `json:"BindResourceGroups,omitempty" xml:"BindResourceGroups,omitempty" type:"Repeated"`
	// The protection objects to bind. Specify the value in the [**"XX1","XX2",...**] format.
	BindResources []*string `json:"BindResources,omitempty" xml:"BindResources,omitempty" type:"Repeated"`
	// The client token that is used to ensure the idempotence of the request. If you do not specify this parameter, idempotence is not verified. The client generates the token value and ensures that it is unique across different requests. Use a UUID. The token must be 1 to 64 characters in length and can contain only letters, digits, and hyphens (-). It is case-sensitive.
	//
	// - When you retry a request, use the same **ClientToken*	- and keep other business request parameters unchanged.
	//
	// - Within the idempotence validity period, if the original request is successfully executed, a repeated request returns the business result of the original request.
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
	// Specifies whether to enable the dry-run mode. If you do not specify this parameter, a normal request is initiated. Valid values:
	//
	// - **true**: initiates a dry-run request. The system only checks whether the request meets the execution conditions and does not perform the operations specified in the request. If the dry run fails, the system returns the corresponding error code. If the dry run succeeds, the system returns the Defense.Control.DryRunOperation error code.
	//
	// - **false**: initiates a normal request. If the check succeeds, the system performs the operations specified in the request.
	//
	// example:
	//
	// false
	DryRun *bool `json:"DryRun,omitempty" xml:"DryRun,omitempty"`
	// Instance ID of the WAF instance.
	//
	// > You can call the [DescribeInstance](https://help.aliyun.com/document_detail/433756.html) operation to query instance ID of the WAF instance.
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
	// The ID of the protection template.
	//
	// This parameter is required.
	//
	// example:
	//
	// 2291
	TemplateId *int64 `json:"TemplateId,omitempty" xml:"TemplateId,omitempty"`
	// The IDs of the protection assets to unbind. Specify the value in the ["XX1","XX2",...] format.
	UnbindAssets []*string `json:"UnbindAssets,omitempty" xml:"UnbindAssets,omitempty" type:"Repeated"`
	// The protection object groups to unbind. Specify the value in the [**"group1","group2",...**] format.
	UnbindResourceGroups []*string `json:"UnbindResourceGroups,omitempty" xml:"UnbindResourceGroups,omitempty" type:"Repeated"`
	// The protection objects to unbind. Specify the value in the [**"XX1","XX2",...**] format.
	UnbindResources []*string `json:"UnbindResources,omitempty" xml:"UnbindResources,omitempty" type:"Repeated"`
}

func (s ModifyTemplateResourcesRequest) String() string {
	return dara.Prettify(s)
}

func (s ModifyTemplateResourcesRequest) GoString() string {
	return s.String()
}

func (s *ModifyTemplateResourcesRequest) GetBindAssets() []*string {
	return s.BindAssets
}

func (s *ModifyTemplateResourcesRequest) GetBindResourceGroups() []*string {
	return s.BindResourceGroups
}

func (s *ModifyTemplateResourcesRequest) GetBindResources() []*string {
	return s.BindResources
}

func (s *ModifyTemplateResourcesRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *ModifyTemplateResourcesRequest) GetDryRun() *bool {
	return s.DryRun
}

func (s *ModifyTemplateResourcesRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *ModifyTemplateResourcesRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *ModifyTemplateResourcesRequest) GetResourceManagerResourceGroupId() *string {
	return s.ResourceManagerResourceGroupId
}

func (s *ModifyTemplateResourcesRequest) GetTemplateId() *int64 {
	return s.TemplateId
}

func (s *ModifyTemplateResourcesRequest) GetUnbindAssets() []*string {
	return s.UnbindAssets
}

func (s *ModifyTemplateResourcesRequest) GetUnbindResourceGroups() []*string {
	return s.UnbindResourceGroups
}

func (s *ModifyTemplateResourcesRequest) GetUnbindResources() []*string {
	return s.UnbindResources
}

func (s *ModifyTemplateResourcesRequest) SetBindAssets(v []*string) *ModifyTemplateResourcesRequest {
	s.BindAssets = v
	return s
}

func (s *ModifyTemplateResourcesRequest) SetBindResourceGroups(v []*string) *ModifyTemplateResourcesRequest {
	s.BindResourceGroups = v
	return s
}

func (s *ModifyTemplateResourcesRequest) SetBindResources(v []*string) *ModifyTemplateResourcesRequest {
	s.BindResources = v
	return s
}

func (s *ModifyTemplateResourcesRequest) SetClientToken(v string) *ModifyTemplateResourcesRequest {
	s.ClientToken = &v
	return s
}

func (s *ModifyTemplateResourcesRequest) SetDryRun(v bool) *ModifyTemplateResourcesRequest {
	s.DryRun = &v
	return s
}

func (s *ModifyTemplateResourcesRequest) SetInstanceId(v string) *ModifyTemplateResourcesRequest {
	s.InstanceId = &v
	return s
}

func (s *ModifyTemplateResourcesRequest) SetRegionId(v string) *ModifyTemplateResourcesRequest {
	s.RegionId = &v
	return s
}

func (s *ModifyTemplateResourcesRequest) SetResourceManagerResourceGroupId(v string) *ModifyTemplateResourcesRequest {
	s.ResourceManagerResourceGroupId = &v
	return s
}

func (s *ModifyTemplateResourcesRequest) SetTemplateId(v int64) *ModifyTemplateResourcesRequest {
	s.TemplateId = &v
	return s
}

func (s *ModifyTemplateResourcesRequest) SetUnbindAssets(v []*string) *ModifyTemplateResourcesRequest {
	s.UnbindAssets = v
	return s
}

func (s *ModifyTemplateResourcesRequest) SetUnbindResourceGroups(v []*string) *ModifyTemplateResourcesRequest {
	s.UnbindResourceGroups = v
	return s
}

func (s *ModifyTemplateResourcesRequest) SetUnbindResources(v []*string) *ModifyTemplateResourcesRequest {
	s.UnbindResources = v
	return s
}

func (s *ModifyTemplateResourcesRequest) Validate() error {
	return dara.Validate(s)
}
