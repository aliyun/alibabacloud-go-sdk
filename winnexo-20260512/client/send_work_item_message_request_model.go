// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSendWorkItemMessageRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAppToken(v string) *SendWorkItemMessageRequest
	GetAppToken() *string
	SetCollaborationGroupId(v string) *SendWorkItemMessageRequest
	GetCollaborationGroupId() *string
	SetContent(v string) *SendWorkItemMessageRequest
	GetContent() *string
	SetConversationId(v string) *SendWorkItemMessageRequest
	GetConversationId() *string
	SetOpsUserCode(v string) *SendWorkItemMessageRequest
	GetOpsUserCode() *string
	SetOpsUserId(v string) *SendWorkItemMessageRequest
	GetOpsUserId() *string
	SetTenantId(v string) *SendWorkItemMessageRequest
	GetTenantId() *string
	SetWorkItemId(v string) *SendWorkItemMessageRequest
	GetWorkItemId() *string
}

type SendWorkItemMessageRequest struct {
	// The platform application token issued by the console. If specified, the operation is executed as the user identified by opsUserId or opsUserCode.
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
	// The body of the user message. The value cannot be empty and can be up to 32,768 characters in length.
	//
	// This parameter is required.
	//
	// example:
	//
	// Compile a list of next steps based on our recent discussion
	Content *string `json:"content,omitempty" xml:"content,omitempty"`
	// The conversation ID returned by the create free exploration operation. You must specify at least one of workItemId and conversationId. If both are specified, they must be consistent.
	//
	// example:
	//
	// 01234567-89ab-4def-8123-456789abcdef
	ConversationId *string `json:"conversationId,omitempty" xml:"conversationId,omitempty"`
	// The proxy user identifier value, which corresponds to the identifier configured in the application credentials (winnexo_uid, source_uid, or user attribute code). You must specify either opsUserId or opsUserCode. If both are specified, opsUserId takes precedence.
	//
	// example:
	//
	// alice
	OpsUserCode *string `json:"opsUserCode,omitempty" xml:"opsUserCode,omitempty"`
	// The proxy user identifier value, which corresponds to the identifier configured in the application credentials (winnexo_uid, source_uid, or user attribute code). You must specify either opsUserId or opsUserCode. If both are specified, opsUserId takes precedence.
	//
	// example:
	//
	// 10001
	OpsUserId *string `json:"opsUserId,omitempty" xml:"opsUserId,omitempty"`
	// The tenant ID. If not specified, the default tenant of the caller is used.
	//
	// example:
	//
	// 10001
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
	// The free exploration work item ID. This parameter is compatible with the legacy-topic:<conversationId> format. You must specify at least one of workItemId and conversationId. If both are specified, they must point to the same session.
	//
	// example:
	//
	// wi_0123456789abcdef0123456789abcdef
	WorkItemId *string `json:"workItemId,omitempty" xml:"workItemId,omitempty"`
}

func (s SendWorkItemMessageRequest) String() string {
	return dara.Prettify(s)
}

func (s SendWorkItemMessageRequest) GoString() string {
	return s.String()
}

func (s *SendWorkItemMessageRequest) GetAppToken() *string {
	return s.AppToken
}

func (s *SendWorkItemMessageRequest) GetCollaborationGroupId() *string {
	return s.CollaborationGroupId
}

func (s *SendWorkItemMessageRequest) GetContent() *string {
	return s.Content
}

func (s *SendWorkItemMessageRequest) GetConversationId() *string {
	return s.ConversationId
}

func (s *SendWorkItemMessageRequest) GetOpsUserCode() *string {
	return s.OpsUserCode
}

func (s *SendWorkItemMessageRequest) GetOpsUserId() *string {
	return s.OpsUserId
}

func (s *SendWorkItemMessageRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *SendWorkItemMessageRequest) GetWorkItemId() *string {
	return s.WorkItemId
}

func (s *SendWorkItemMessageRequest) SetAppToken(v string) *SendWorkItemMessageRequest {
	s.AppToken = &v
	return s
}

func (s *SendWorkItemMessageRequest) SetCollaborationGroupId(v string) *SendWorkItemMessageRequest {
	s.CollaborationGroupId = &v
	return s
}

func (s *SendWorkItemMessageRequest) SetContent(v string) *SendWorkItemMessageRequest {
	s.Content = &v
	return s
}

func (s *SendWorkItemMessageRequest) SetConversationId(v string) *SendWorkItemMessageRequest {
	s.ConversationId = &v
	return s
}

func (s *SendWorkItemMessageRequest) SetOpsUserCode(v string) *SendWorkItemMessageRequest {
	s.OpsUserCode = &v
	return s
}

func (s *SendWorkItemMessageRequest) SetOpsUserId(v string) *SendWorkItemMessageRequest {
	s.OpsUserId = &v
	return s
}

func (s *SendWorkItemMessageRequest) SetTenantId(v string) *SendWorkItemMessageRequest {
	s.TenantId = &v
	return s
}

func (s *SendWorkItemMessageRequest) SetWorkItemId(v string) *SendWorkItemMessageRequest {
	s.WorkItemId = &v
	return s
}

func (s *SendWorkItemMessageRequest) Validate() error {
	return dara.Validate(s)
}
