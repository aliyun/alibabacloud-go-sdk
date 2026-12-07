// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateWorkflowInstanceShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAcceptanceCriteria(v string) *CreateWorkflowInstanceShrinkRequest
	GetAcceptanceCriteria() *string
	SetAppToken(v string) *CreateWorkflowInstanceShrinkRequest
	GetAppToken() *string
	SetBusinessId(v string) *CreateWorkflowInstanceShrinkRequest
	GetBusinessId() *string
	SetCollaborationGroupId(v string) *CreateWorkflowInstanceShrinkRequest
	GetCollaborationGroupId() *string
	SetInitiator(v string) *CreateWorkflowInstanceShrinkRequest
	GetInitiator() *string
	SetOpsUserCode(v string) *CreateWorkflowInstanceShrinkRequest
	GetOpsUserCode() *string
	SetOpsUserId(v string) *CreateWorkflowInstanceShrinkRequest
	GetOpsUserId() *string
	SetPriority(v string) *CreateWorkflowInstanceShrinkRequest
	GetPriority() *string
	SetTemplateId(v string) *CreateWorkflowInstanceShrinkRequest
	GetTemplateId() *string
	SetTenantId(v string) *CreateWorkflowInstanceShrinkRequest
	GetTenantId() *string
	SetTitle(v string) *CreateWorkflowInstanceShrinkRequest
	GetTitle() *string
	SetVariablesShrink(v string) *CreateWorkflowInstanceShrinkRequest
	GetVariablesShrink() *string
}

type CreateWorkflowInstanceShrinkRequest struct {
	// The required acceptance criteria for the workflow.
	//
	// This parameter is required.
	//
	// example:
	//
	// Complete all approval nodes and generate the report
	AcceptanceCriteria *string `json:"acceptanceCriteria,omitempty" xml:"acceptanceCriteria,omitempty"`
	// The platform application token issued by the console. If you specify this parameter, the operation is executed as the user identified by opsUserId or opsUserCode.
	//
	// example:
	//
	// wn_app_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
	AppToken *string `json:"appToken,omitempty" xml:"appToken,omitempty"`
	// The unique requirement ID in the workspace. Repeated requests are idempotent.
	//
	// This parameter is required.
	//
	// example:
	//
	// REQ-1001
	BusinessId *string `json:"businessId,omitempty" xml:"businessId,omitempty"`
	// The ID of the collaboration workspace.
	//
	// This parameter is required.
	//
	// example:
	//
	// cg_20261016_abc123
	CollaborationGroupId *string `json:"collaborationGroupId,omitempty" xml:"collaborationGroupId,omitempty"`
	// The display label of the external initiator.
	//
	// example:
	//
	// External initiator Zhang San
	Initiator *string `json:"initiator,omitempty" xml:"initiator,omitempty"`
	// The proxy user identifier that corresponds to the identifier configured in the application credential, such as winnexo_uid, source_uid, or a user attribute code. Specify either opsUserId or opsUserCode. If both are specified, opsUserId takes precedence.
	//
	// example:
	//
	// alice
	OpsUserCode *string `json:"opsUserCode,omitempty" xml:"opsUserCode,omitempty"`
	// The proxy user identifier that corresponds to the identifier configured in the application credential, such as winnexo_uid, source_uid, or a user attribute code. Specify either opsUserId or opsUserCode. If both are specified, opsUserId takes precedence.
	//
	// example:
	//
	// 10001
	OpsUserId *string `json:"opsUserId,omitempty" xml:"opsUserId,omitempty"`
	// The priority of the work item.
	//
	// example:
	//
	// HIGH
	Priority *string `json:"priority,omitempty" xml:"priority,omitempty"`
	// The ID of the workflow template. The maximum length is 64 characters.
	//
	// This parameter is required.
	//
	// example:
	//
	// wft_20261016_abc123
	TemplateId *string `json:"templateId,omitempty" xml:"templateId,omitempty"`
	// The tenant ID. This is a common parameter. For winnexo-cli, pass this parameter explicitly by using --tenant-id.
	//
	// example:
	//
	// 10000
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
	// The title of the requirement.
	//
	// This parameter is required.
	//
	// example:
	//
	// Quarterly business analysis report
	Title *string `json:"title,omitempty" xml:"title,omitempty"`
	// The business variable object. The tags field can be a list of string tags.
	//
	// example:
	//
	// {"tags":["Quarterly report"]}
	VariablesShrink *string `json:"variables,omitempty" xml:"variables,omitempty"`
}

func (s CreateWorkflowInstanceShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateWorkflowInstanceShrinkRequest) GoString() string {
	return s.String()
}

func (s *CreateWorkflowInstanceShrinkRequest) GetAcceptanceCriteria() *string {
	return s.AcceptanceCriteria
}

func (s *CreateWorkflowInstanceShrinkRequest) GetAppToken() *string {
	return s.AppToken
}

func (s *CreateWorkflowInstanceShrinkRequest) GetBusinessId() *string {
	return s.BusinessId
}

func (s *CreateWorkflowInstanceShrinkRequest) GetCollaborationGroupId() *string {
	return s.CollaborationGroupId
}

func (s *CreateWorkflowInstanceShrinkRequest) GetInitiator() *string {
	return s.Initiator
}

func (s *CreateWorkflowInstanceShrinkRequest) GetOpsUserCode() *string {
	return s.OpsUserCode
}

func (s *CreateWorkflowInstanceShrinkRequest) GetOpsUserId() *string {
	return s.OpsUserId
}

func (s *CreateWorkflowInstanceShrinkRequest) GetPriority() *string {
	return s.Priority
}

func (s *CreateWorkflowInstanceShrinkRequest) GetTemplateId() *string {
	return s.TemplateId
}

func (s *CreateWorkflowInstanceShrinkRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *CreateWorkflowInstanceShrinkRequest) GetTitle() *string {
	return s.Title
}

func (s *CreateWorkflowInstanceShrinkRequest) GetVariablesShrink() *string {
	return s.VariablesShrink
}

func (s *CreateWorkflowInstanceShrinkRequest) SetAcceptanceCriteria(v string) *CreateWorkflowInstanceShrinkRequest {
	s.AcceptanceCriteria = &v
	return s
}

func (s *CreateWorkflowInstanceShrinkRequest) SetAppToken(v string) *CreateWorkflowInstanceShrinkRequest {
	s.AppToken = &v
	return s
}

func (s *CreateWorkflowInstanceShrinkRequest) SetBusinessId(v string) *CreateWorkflowInstanceShrinkRequest {
	s.BusinessId = &v
	return s
}

func (s *CreateWorkflowInstanceShrinkRequest) SetCollaborationGroupId(v string) *CreateWorkflowInstanceShrinkRequest {
	s.CollaborationGroupId = &v
	return s
}

func (s *CreateWorkflowInstanceShrinkRequest) SetInitiator(v string) *CreateWorkflowInstanceShrinkRequest {
	s.Initiator = &v
	return s
}

func (s *CreateWorkflowInstanceShrinkRequest) SetOpsUserCode(v string) *CreateWorkflowInstanceShrinkRequest {
	s.OpsUserCode = &v
	return s
}

func (s *CreateWorkflowInstanceShrinkRequest) SetOpsUserId(v string) *CreateWorkflowInstanceShrinkRequest {
	s.OpsUserId = &v
	return s
}

func (s *CreateWorkflowInstanceShrinkRequest) SetPriority(v string) *CreateWorkflowInstanceShrinkRequest {
	s.Priority = &v
	return s
}

func (s *CreateWorkflowInstanceShrinkRequest) SetTemplateId(v string) *CreateWorkflowInstanceShrinkRequest {
	s.TemplateId = &v
	return s
}

func (s *CreateWorkflowInstanceShrinkRequest) SetTenantId(v string) *CreateWorkflowInstanceShrinkRequest {
	s.TenantId = &v
	return s
}

func (s *CreateWorkflowInstanceShrinkRequest) SetTitle(v string) *CreateWorkflowInstanceShrinkRequest {
	s.Title = &v
	return s
}

func (s *CreateWorkflowInstanceShrinkRequest) SetVariablesShrink(v string) *CreateWorkflowInstanceShrinkRequest {
	s.VariablesShrink = &v
	return s
}

func (s *CreateWorkflowInstanceShrinkRequest) Validate() error {
	return dara.Validate(s)
}
