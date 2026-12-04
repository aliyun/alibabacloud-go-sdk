// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGenerateWorkflowTemplateDraftRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAppToken(v string) *GenerateWorkflowTemplateDraftRequest
	GetAppToken() *string
	SetCollaborationGroupId(v string) *GenerateWorkflowTemplateDraftRequest
	GetCollaborationGroupId() *string
	SetOpsUserCode(v string) *GenerateWorkflowTemplateDraftRequest
	GetOpsUserCode() *string
	SetOpsUserId(v string) *GenerateWorkflowTemplateDraftRequest
	GetOpsUserId() *string
	SetPreviousDraft(v map[string]interface{}) *GenerateWorkflowTemplateDraftRequest
	GetPreviousDraft() map[string]interface{}
	SetRequirement(v string) *GenerateWorkflowTemplateDraftRequest
	GetRequirement() *string
	SetTenantId(v string) *GenerateWorkflowTemplateDraftRequest
	GetTenantId() *string
}

type GenerateWorkflowTemplateDraftRequest struct {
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
	PreviousDraft map[string]interface{} `json:"previousDraft,omitempty" xml:"previousDraft,omitempty"`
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

func (s GenerateWorkflowTemplateDraftRequest) String() string {
	return dara.Prettify(s)
}

func (s GenerateWorkflowTemplateDraftRequest) GoString() string {
	return s.String()
}

func (s *GenerateWorkflowTemplateDraftRequest) GetAppToken() *string {
	return s.AppToken
}

func (s *GenerateWorkflowTemplateDraftRequest) GetCollaborationGroupId() *string {
	return s.CollaborationGroupId
}

func (s *GenerateWorkflowTemplateDraftRequest) GetOpsUserCode() *string {
	return s.OpsUserCode
}

func (s *GenerateWorkflowTemplateDraftRequest) GetOpsUserId() *string {
	return s.OpsUserId
}

func (s *GenerateWorkflowTemplateDraftRequest) GetPreviousDraft() map[string]interface{} {
	return s.PreviousDraft
}

func (s *GenerateWorkflowTemplateDraftRequest) GetRequirement() *string {
	return s.Requirement
}

func (s *GenerateWorkflowTemplateDraftRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *GenerateWorkflowTemplateDraftRequest) SetAppToken(v string) *GenerateWorkflowTemplateDraftRequest {
	s.AppToken = &v
	return s
}

func (s *GenerateWorkflowTemplateDraftRequest) SetCollaborationGroupId(v string) *GenerateWorkflowTemplateDraftRequest {
	s.CollaborationGroupId = &v
	return s
}

func (s *GenerateWorkflowTemplateDraftRequest) SetOpsUserCode(v string) *GenerateWorkflowTemplateDraftRequest {
	s.OpsUserCode = &v
	return s
}

func (s *GenerateWorkflowTemplateDraftRequest) SetOpsUserId(v string) *GenerateWorkflowTemplateDraftRequest {
	s.OpsUserId = &v
	return s
}

func (s *GenerateWorkflowTemplateDraftRequest) SetPreviousDraft(v map[string]interface{}) *GenerateWorkflowTemplateDraftRequest {
	s.PreviousDraft = v
	return s
}

func (s *GenerateWorkflowTemplateDraftRequest) SetRequirement(v string) *GenerateWorkflowTemplateDraftRequest {
	s.Requirement = &v
	return s
}

func (s *GenerateWorkflowTemplateDraftRequest) SetTenantId(v string) *GenerateWorkflowTemplateDraftRequest {
	s.TenantId = &v
	return s
}

func (s *GenerateWorkflowTemplateDraftRequest) Validate() error {
	return dara.Validate(s)
}
