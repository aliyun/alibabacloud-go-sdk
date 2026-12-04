// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetTodoRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAppToken(v string) *GetTodoRequest
	GetAppToken() *string
	SetMessageId(v string) *GetTodoRequest
	GetMessageId() *string
	SetOpsUserCode(v string) *GetTodoRequest
	GetOpsUserCode() *string
	SetOpsUserId(v string) *GetTodoRequest
	GetOpsUserId() *string
	SetTenantId(v string) *GetTodoRequest
	GetTenantId() *string
	SetTodoId(v string) *GetTodoRequest
	GetTodoId() *string
	SetWorkItemId(v string) *GetTodoRequest
	GetWorkItemId() *string
}

type GetTodoRequest struct {
	// The platform application token issued by the console. If specified, the operation is executed as the user identified by opsUserId or opsUserCode.
	//
	// example:
	//
	// wn_app_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
	AppToken *string `json:"appToken,omitempty" xml:"appToken,omitempty"`
	// The assistant message ID. Used to query multiple to-do items by message.
	//
	// example:
	//
	// msg-1
	MessageId *string `json:"messageId,omitempty" xml:"messageId,omitempty"`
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
	// The to-do item ID. Used for get operations.
	//
	// example:
	//
	// todo_abc123
	TodoId *string `json:"todoId,omitempty" xml:"todoId,omitempty"`
	// The work item ID. Used to query multiple to-do items by source.
	//
	// example:
	//
	// wi_1
	WorkItemId *string `json:"workItemId,omitempty" xml:"workItemId,omitempty"`
}

func (s GetTodoRequest) String() string {
	return dara.Prettify(s)
}

func (s GetTodoRequest) GoString() string {
	return s.String()
}

func (s *GetTodoRequest) GetAppToken() *string {
	return s.AppToken
}

func (s *GetTodoRequest) GetMessageId() *string {
	return s.MessageId
}

func (s *GetTodoRequest) GetOpsUserCode() *string {
	return s.OpsUserCode
}

func (s *GetTodoRequest) GetOpsUserId() *string {
	return s.OpsUserId
}

func (s *GetTodoRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *GetTodoRequest) GetTodoId() *string {
	return s.TodoId
}

func (s *GetTodoRequest) GetWorkItemId() *string {
	return s.WorkItemId
}

func (s *GetTodoRequest) SetAppToken(v string) *GetTodoRequest {
	s.AppToken = &v
	return s
}

func (s *GetTodoRequest) SetMessageId(v string) *GetTodoRequest {
	s.MessageId = &v
	return s
}

func (s *GetTodoRequest) SetOpsUserCode(v string) *GetTodoRequest {
	s.OpsUserCode = &v
	return s
}

func (s *GetTodoRequest) SetOpsUserId(v string) *GetTodoRequest {
	s.OpsUserId = &v
	return s
}

func (s *GetTodoRequest) SetTenantId(v string) *GetTodoRequest {
	s.TenantId = &v
	return s
}

func (s *GetTodoRequest) SetTodoId(v string) *GetTodoRequest {
	s.TodoId = &v
	return s
}

func (s *GetTodoRequest) SetWorkItemId(v string) *GetTodoRequest {
	s.WorkItemId = &v
	return s
}

func (s *GetTodoRequest) Validate() error {
	return dara.Validate(s)
}
