// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateTodoShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAppToken(v string) *CreateTodoShrinkRequest
	GetAppToken() *string
	SetAssigneeUserIdsShrink(v string) *CreateTodoShrinkRequest
	GetAssigneeUserIdsShrink() *string
	SetCollaborationGroupId(v string) *CreateTodoShrinkRequest
	GetCollaborationGroupId() *string
	SetOpsUserCode(v string) *CreateTodoShrinkRequest
	GetOpsUserCode() *string
	SetOpsUserId(v string) *CreateTodoShrinkRequest
	GetOpsUserId() *string
	SetPriority(v string) *CreateTodoShrinkRequest
	GetPriority() *string
	SetQuestionsShrink(v string) *CreateTodoShrinkRequest
	GetQuestionsShrink() *string
	SetSourceContextShrink(v string) *CreateTodoShrinkRequest
	GetSourceContextShrink() *string
	SetSourceType(v string) *CreateTodoShrinkRequest
	GetSourceType() *string
	SetTenantId(v string) *CreateTodoShrinkRequest
	GetTenantId() *string
	SetTitle(v string) *CreateTodoShrinkRequest
	GetTitle() *string
}

type CreateTodoShrinkRequest struct {
	// The platform application token issued by the console. If specified, the operation is performed as the user specified by opsUserId or opsUserCode.
	//
	// example:
	//
	// wn_app_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
	AppToken *string `json:"appToken,omitempty" xml:"appToken,omitempty"`
	// The list of platform user IDs of the assignees. You can specify 1 to 100 IDs. Duplicate IDs are removed.
	//
	// This parameter is required.
	//
	// example:
	//
	// ["10086","10087"]
	AssigneeUserIdsShrink *string `json:"assigneeUserIds,omitempty" xml:"assigneeUserIds,omitempty"`
	// The ID of the collaboration workspace. This parameter is optional.
	//
	// example:
	//
	// cg_123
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
	// The priority.
	//
	// example:
	//
	// MEDIUM
	Priority *string `json:"priority,omitempty" xml:"priority,omitempty"`
	// The list of questions. You can specify 1 to N questions.
	//
	// This parameter is required.
	//
	// example:
	//
	// [{"question":"Whether to approve","mode":"SINGLE_CHOICE","required":"true","options":[{"label":"Approve","description":"Additional description for the option","recommended":"false"}],"allowCustom":"false","customLabel":"Other","customPlaceholder":"Please specify","customMaxLength":"200","placeholder":"Please enter","maxLength":"500"}]
	QuestionsShrink *string `json:"questions,omitempty" xml:"questions,omitempty"`
	// The source context. The value is passed through and stored in the database as-is without verification.
	//
	// This parameter is required.
	//
	// example:
	//
	// {"source":"openapi"}
	SourceContextShrink *string `json:"sourceContext,omitempty" xml:"sourceContext,omitempty"`
	// The source of the to-do item. Only OPEN_API is supported.
	//
	// This parameter is required.
	//
	// example:
	//
	// OPEN_API
	SourceType *string `json:"sourceType,omitempty" xml:"sourceType,omitempty"`
	// The tenant ID. This is a common parameter. If not specified, the default tenant of the caller is used.
	//
	// example:
	//
	// 10000
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
	// The title of the to-do item. The title can be up to 200 characters in length.
	//
	// This parameter is required.
	//
	// example:
	//
	// Governance approval
	Title *string `json:"title,omitempty" xml:"title,omitempty"`
}

func (s CreateTodoShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateTodoShrinkRequest) GoString() string {
	return s.String()
}

func (s *CreateTodoShrinkRequest) GetAppToken() *string {
	return s.AppToken
}

func (s *CreateTodoShrinkRequest) GetAssigneeUserIdsShrink() *string {
	return s.AssigneeUserIdsShrink
}

func (s *CreateTodoShrinkRequest) GetCollaborationGroupId() *string {
	return s.CollaborationGroupId
}

func (s *CreateTodoShrinkRequest) GetOpsUserCode() *string {
	return s.OpsUserCode
}

func (s *CreateTodoShrinkRequest) GetOpsUserId() *string {
	return s.OpsUserId
}

func (s *CreateTodoShrinkRequest) GetPriority() *string {
	return s.Priority
}

func (s *CreateTodoShrinkRequest) GetQuestionsShrink() *string {
	return s.QuestionsShrink
}

func (s *CreateTodoShrinkRequest) GetSourceContextShrink() *string {
	return s.SourceContextShrink
}

func (s *CreateTodoShrinkRequest) GetSourceType() *string {
	return s.SourceType
}

func (s *CreateTodoShrinkRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *CreateTodoShrinkRequest) GetTitle() *string {
	return s.Title
}

func (s *CreateTodoShrinkRequest) SetAppToken(v string) *CreateTodoShrinkRequest {
	s.AppToken = &v
	return s
}

func (s *CreateTodoShrinkRequest) SetAssigneeUserIdsShrink(v string) *CreateTodoShrinkRequest {
	s.AssigneeUserIdsShrink = &v
	return s
}

func (s *CreateTodoShrinkRequest) SetCollaborationGroupId(v string) *CreateTodoShrinkRequest {
	s.CollaborationGroupId = &v
	return s
}

func (s *CreateTodoShrinkRequest) SetOpsUserCode(v string) *CreateTodoShrinkRequest {
	s.OpsUserCode = &v
	return s
}

func (s *CreateTodoShrinkRequest) SetOpsUserId(v string) *CreateTodoShrinkRequest {
	s.OpsUserId = &v
	return s
}

func (s *CreateTodoShrinkRequest) SetPriority(v string) *CreateTodoShrinkRequest {
	s.Priority = &v
	return s
}

func (s *CreateTodoShrinkRequest) SetQuestionsShrink(v string) *CreateTodoShrinkRequest {
	s.QuestionsShrink = &v
	return s
}

func (s *CreateTodoShrinkRequest) SetSourceContextShrink(v string) *CreateTodoShrinkRequest {
	s.SourceContextShrink = &v
	return s
}

func (s *CreateTodoShrinkRequest) SetSourceType(v string) *CreateTodoShrinkRequest {
	s.SourceType = &v
	return s
}

func (s *CreateTodoShrinkRequest) SetTenantId(v string) *CreateTodoShrinkRequest {
	s.TenantId = &v
	return s
}

func (s *CreateTodoShrinkRequest) SetTitle(v string) *CreateTodoShrinkRequest {
	s.Title = &v
	return s
}

func (s *CreateTodoShrinkRequest) Validate() error {
	return dara.Validate(s)
}
