// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGenerateWorkflowTemplateDraftShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAppToken(v string) *GenerateWorkflowTemplateDraftShrinkRequest
	GetAppToken() *string
	SetCollaborationGroupId(v string) *GenerateWorkflowTemplateDraftShrinkRequest
	GetCollaborationGroupId() *string
	SetOpsUserCode(v string) *GenerateWorkflowTemplateDraftShrinkRequest
	GetOpsUserCode() *string
	SetOpsUserId(v string) *GenerateWorkflowTemplateDraftShrinkRequest
	GetOpsUserId() *string
	SetPreviousDraftShrink(v string) *GenerateWorkflowTemplateDraftShrinkRequest
	GetPreviousDraftShrink() *string
	SetRequirement(v string) *GenerateWorkflowTemplateDraftShrinkRequest
	GetRequirement() *string
	SetTenantId(v string) *GenerateWorkflowTemplateDraftShrinkRequest
	GetTenantId() *string
}

type GenerateWorkflowTemplateDraftShrinkRequest struct {
	// The platform application token issued by the console. If specified, the operation is executed as the user identified by opsUserId or opsUserCode.
	//
	// example:
	//
	// wn_app_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
	AppToken *string `json:"appToken,omitempty" xml:"appToken,omitempty"`
	// The ID of the collaboration workspace.
	//
	// This parameter is required.
	//
	// example:
	//
	// cg_9401
	CollaborationGroupId *string `json:"collaborationGroupId,omitempty" xml:"collaborationGroupId,omitempty"`
	// The proxy user code, which is unique within the tenant. This parameter is used only when the application credential is configured as source_uid.
	//
	// example:
	//
	// alice
	OpsUserCode *string `json:"opsUserCode,omitempty" xml:"opsUserCode,omitempty"`
	// The proxy user ID, which is the WINNEXO platform user ID. This parameter is used only when the application credential is configured as winnexo_uid.
	//
	// example:
	//
	// 10001
	OpsUserId *string `json:"opsUserId,omitempty" xml:"opsUserId,omitempty"`
	// The draft from the previous round. If provided, the new draft is iteratively modified based on this draft.
	//
	// example:
	//
	// {"name":"Customer Complaint Handling Process","schemaVersion":2,"steps":[{"stepId":"collect","sortOrder":1,"name":"Collect Customer Information","specification":[{"type":"text","content":"Collect customer information"}],"executorType":"MEMBER","executorUserId":10086}],"edges":[]}
	PreviousDraftShrink *string `json:"previousDraft,omitempty" xml:"previousDraft,omitempty"`
	// The description of the template requirement.
	//
	// This parameter is required.
	//
	// example:
	//
	// Generate a three-step process for handling customer complaints
	Requirement *string `json:"requirement,omitempty" xml:"requirement,omitempty"`
	// The tenant ID. This is a common parameter. If not specified, the default tenant of the caller is used.
	//
	// example:
	//
	// 10000
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
}

func (s GenerateWorkflowTemplateDraftShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s GenerateWorkflowTemplateDraftShrinkRequest) GoString() string {
	return s.String()
}

func (s *GenerateWorkflowTemplateDraftShrinkRequest) GetAppToken() *string {
	return s.AppToken
}

func (s *GenerateWorkflowTemplateDraftShrinkRequest) GetCollaborationGroupId() *string {
	return s.CollaborationGroupId
}

func (s *GenerateWorkflowTemplateDraftShrinkRequest) GetOpsUserCode() *string {
	return s.OpsUserCode
}

func (s *GenerateWorkflowTemplateDraftShrinkRequest) GetOpsUserId() *string {
	return s.OpsUserId
}

func (s *GenerateWorkflowTemplateDraftShrinkRequest) GetPreviousDraftShrink() *string {
	return s.PreviousDraftShrink
}

func (s *GenerateWorkflowTemplateDraftShrinkRequest) GetRequirement() *string {
	return s.Requirement
}

func (s *GenerateWorkflowTemplateDraftShrinkRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *GenerateWorkflowTemplateDraftShrinkRequest) SetAppToken(v string) *GenerateWorkflowTemplateDraftShrinkRequest {
	s.AppToken = &v
	return s
}

func (s *GenerateWorkflowTemplateDraftShrinkRequest) SetCollaborationGroupId(v string) *GenerateWorkflowTemplateDraftShrinkRequest {
	s.CollaborationGroupId = &v
	return s
}

func (s *GenerateWorkflowTemplateDraftShrinkRequest) SetOpsUserCode(v string) *GenerateWorkflowTemplateDraftShrinkRequest {
	s.OpsUserCode = &v
	return s
}

func (s *GenerateWorkflowTemplateDraftShrinkRequest) SetOpsUserId(v string) *GenerateWorkflowTemplateDraftShrinkRequest {
	s.OpsUserId = &v
	return s
}

func (s *GenerateWorkflowTemplateDraftShrinkRequest) SetPreviousDraftShrink(v string) *GenerateWorkflowTemplateDraftShrinkRequest {
	s.PreviousDraftShrink = &v
	return s
}

func (s *GenerateWorkflowTemplateDraftShrinkRequest) SetRequirement(v string) *GenerateWorkflowTemplateDraftShrinkRequest {
	s.Requirement = &v
	return s
}

func (s *GenerateWorkflowTemplateDraftShrinkRequest) SetTenantId(v string) *GenerateWorkflowTemplateDraftShrinkRequest {
	s.TenantId = &v
	return s
}

func (s *GenerateWorkflowTemplateDraftShrinkRequest) Validate() error {
	return dara.Validate(s)
}
