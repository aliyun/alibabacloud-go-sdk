// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateWorkflowInstanceRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAcceptanceCriteria(v string) *CreateWorkflowInstanceRequest
	GetAcceptanceCriteria() *string
	SetAppToken(v string) *CreateWorkflowInstanceRequest
	GetAppToken() *string
	SetBusinessId(v string) *CreateWorkflowInstanceRequest
	GetBusinessId() *string
	SetCollaborationGroupId(v string) *CreateWorkflowInstanceRequest
	GetCollaborationGroupId() *string
	SetInitiator(v string) *CreateWorkflowInstanceRequest
	GetInitiator() *string
	SetOpsUserCode(v string) *CreateWorkflowInstanceRequest
	GetOpsUserCode() *string
	SetOpsUserId(v string) *CreateWorkflowInstanceRequest
	GetOpsUserId() *string
	SetPriority(v string) *CreateWorkflowInstanceRequest
	GetPriority() *string
	SetTemplateId(v string) *CreateWorkflowInstanceRequest
	GetTemplateId() *string
	SetTenantId(v string) *CreateWorkflowInstanceRequest
	GetTenantId() *string
	SetTitle(v string) *CreateWorkflowInstanceRequest
	GetTitle() *string
	SetVariables(v map[string]interface{}) *CreateWorkflowInstanceRequest
	GetVariables() map[string]interface{}
}

type CreateWorkflowInstanceRequest struct {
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
	Variables map[string]interface{} `json:"variables,omitempty" xml:"variables,omitempty"`
}

func (s CreateWorkflowInstanceRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateWorkflowInstanceRequest) GoString() string {
	return s.String()
}

func (s *CreateWorkflowInstanceRequest) GetAcceptanceCriteria() *string {
	return s.AcceptanceCriteria
}

func (s *CreateWorkflowInstanceRequest) GetAppToken() *string {
	return s.AppToken
}

func (s *CreateWorkflowInstanceRequest) GetBusinessId() *string {
	return s.BusinessId
}

func (s *CreateWorkflowInstanceRequest) GetCollaborationGroupId() *string {
	return s.CollaborationGroupId
}

func (s *CreateWorkflowInstanceRequest) GetInitiator() *string {
	return s.Initiator
}

func (s *CreateWorkflowInstanceRequest) GetOpsUserCode() *string {
	return s.OpsUserCode
}

func (s *CreateWorkflowInstanceRequest) GetOpsUserId() *string {
	return s.OpsUserId
}

func (s *CreateWorkflowInstanceRequest) GetPriority() *string {
	return s.Priority
}

func (s *CreateWorkflowInstanceRequest) GetTemplateId() *string {
	return s.TemplateId
}

func (s *CreateWorkflowInstanceRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *CreateWorkflowInstanceRequest) GetTitle() *string {
	return s.Title
}

func (s *CreateWorkflowInstanceRequest) GetVariables() map[string]interface{} {
	return s.Variables
}

func (s *CreateWorkflowInstanceRequest) SetAcceptanceCriteria(v string) *CreateWorkflowInstanceRequest {
	s.AcceptanceCriteria = &v
	return s
}

func (s *CreateWorkflowInstanceRequest) SetAppToken(v string) *CreateWorkflowInstanceRequest {
	s.AppToken = &v
	return s
}

func (s *CreateWorkflowInstanceRequest) SetBusinessId(v string) *CreateWorkflowInstanceRequest {
	s.BusinessId = &v
	return s
}

func (s *CreateWorkflowInstanceRequest) SetCollaborationGroupId(v string) *CreateWorkflowInstanceRequest {
	s.CollaborationGroupId = &v
	return s
}

func (s *CreateWorkflowInstanceRequest) SetInitiator(v string) *CreateWorkflowInstanceRequest {
	s.Initiator = &v
	return s
}

func (s *CreateWorkflowInstanceRequest) SetOpsUserCode(v string) *CreateWorkflowInstanceRequest {
	s.OpsUserCode = &v
	return s
}

func (s *CreateWorkflowInstanceRequest) SetOpsUserId(v string) *CreateWorkflowInstanceRequest {
	s.OpsUserId = &v
	return s
}

func (s *CreateWorkflowInstanceRequest) SetPriority(v string) *CreateWorkflowInstanceRequest {
	s.Priority = &v
	return s
}

func (s *CreateWorkflowInstanceRequest) SetTemplateId(v string) *CreateWorkflowInstanceRequest {
	s.TemplateId = &v
	return s
}

func (s *CreateWorkflowInstanceRequest) SetTenantId(v string) *CreateWorkflowInstanceRequest {
	s.TenantId = &v
	return s
}

func (s *CreateWorkflowInstanceRequest) SetTitle(v string) *CreateWorkflowInstanceRequest {
	s.Title = &v
	return s
}

func (s *CreateWorkflowInstanceRequest) SetVariables(v map[string]interface{}) *CreateWorkflowInstanceRequest {
	s.Variables = v
	return s
}

func (s *CreateWorkflowInstanceRequest) Validate() error {
	return dara.Validate(s)
}
