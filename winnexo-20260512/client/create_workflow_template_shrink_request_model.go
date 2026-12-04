// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateWorkflowTemplateShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAction(v string) *CreateWorkflowTemplateShrinkRequest
	GetAction() *string
	SetAppToken(v string) *CreateWorkflowTemplateShrinkRequest
	GetAppToken() *string
	SetCollaborationGroupId(v string) *CreateWorkflowTemplateShrinkRequest
	GetCollaborationGroupId() *string
	SetDefinitionShrink(v string) *CreateWorkflowTemplateShrinkRequest
	GetDefinitionShrink() *string
	SetOpsUserCode(v string) *CreateWorkflowTemplateShrinkRequest
	GetOpsUserCode() *string
	SetOpsUserId(v string) *CreateWorkflowTemplateShrinkRequest
	GetOpsUserId() *string
	SetTenantId(v string) *CreateWorkflowTemplateShrinkRequest
	GetTenantId() *string
}

type CreateWorkflowTemplateShrinkRequest struct {
	// The write action. Valid values:
	//
	// - SAVE: Saves the template as a draft. The template does not take effect. Node names and assignees can be left empty.
	//
	// - SUBMIT: Saves and submits the template as the only effective version. Complete nodes are required.
	//
	// Default value: SUBMIT.
	//
	// example:
	//
	// SUBMIT
	Action *string `json:"action,omitempty" xml:"action,omitempty"`
	// The platform application token issued by the console. If specified, the operation is executed as the user specified by opsUserId or opsUserCode.
	//
	// example:
	//
	// wn_app_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
	AppToken *string `json:"appToken,omitempty" xml:"appToken,omitempty"`
	// The collaboration space ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// cg_9401
	CollaborationGroupId *string `json:"collaborationGroupId,omitempty" xml:"collaborationGroupId,omitempty"`
	// The complete JSON definition of the template, including name, description, and steps.
	//
	// This parameter is required.
	//
	// example:
	//
	// {"name":"Customer complaint handling process","schemaVersion":2,"steps":[{"stepId":"collect","sortOrder":1,"name":"Collect customer information"}]}
	DefinitionShrink *string `json:"definition,omitempty" xml:"definition,omitempty"`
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
	// The tenant ID. This is a common parameter. If not specified, the default tenant of the caller is used.
	//
	// example:
	//
	// 10000
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
}

func (s CreateWorkflowTemplateShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateWorkflowTemplateShrinkRequest) GoString() string {
	return s.String()
}

func (s *CreateWorkflowTemplateShrinkRequest) GetAction() *string {
	return s.Action
}

func (s *CreateWorkflowTemplateShrinkRequest) GetAppToken() *string {
	return s.AppToken
}

func (s *CreateWorkflowTemplateShrinkRequest) GetCollaborationGroupId() *string {
	return s.CollaborationGroupId
}

func (s *CreateWorkflowTemplateShrinkRequest) GetDefinitionShrink() *string {
	return s.DefinitionShrink
}

func (s *CreateWorkflowTemplateShrinkRequest) GetOpsUserCode() *string {
	return s.OpsUserCode
}

func (s *CreateWorkflowTemplateShrinkRequest) GetOpsUserId() *string {
	return s.OpsUserId
}

func (s *CreateWorkflowTemplateShrinkRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *CreateWorkflowTemplateShrinkRequest) SetAction(v string) *CreateWorkflowTemplateShrinkRequest {
	s.Action = &v
	return s
}

func (s *CreateWorkflowTemplateShrinkRequest) SetAppToken(v string) *CreateWorkflowTemplateShrinkRequest {
	s.AppToken = &v
	return s
}

func (s *CreateWorkflowTemplateShrinkRequest) SetCollaborationGroupId(v string) *CreateWorkflowTemplateShrinkRequest {
	s.CollaborationGroupId = &v
	return s
}

func (s *CreateWorkflowTemplateShrinkRequest) SetDefinitionShrink(v string) *CreateWorkflowTemplateShrinkRequest {
	s.DefinitionShrink = &v
	return s
}

func (s *CreateWorkflowTemplateShrinkRequest) SetOpsUserCode(v string) *CreateWorkflowTemplateShrinkRequest {
	s.OpsUserCode = &v
	return s
}

func (s *CreateWorkflowTemplateShrinkRequest) SetOpsUserId(v string) *CreateWorkflowTemplateShrinkRequest {
	s.OpsUserId = &v
	return s
}

func (s *CreateWorkflowTemplateShrinkRequest) SetTenantId(v string) *CreateWorkflowTemplateShrinkRequest {
	s.TenantId = &v
	return s
}

func (s *CreateWorkflowTemplateShrinkRequest) Validate() error {
	return dara.Validate(s)
}
