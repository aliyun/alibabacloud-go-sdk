// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCancelTodoRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAppToken(v string) *CancelTodoRequest
	GetAppToken() *string
	SetOpsUserCode(v string) *CancelTodoRequest
	GetOpsUserCode() *string
	SetOpsUserId(v string) *CancelTodoRequest
	GetOpsUserId() *string
	SetTenantId(v string) *CancelTodoRequest
	GetTenantId() *string
	SetTodoId(v string) *CancelTodoRequest
	GetTodoId() *string
	SetWorkItemId(v string) *CancelTodoRequest
	GetWorkItemId() *string
}

type CancelTodoRequest struct {
	// The platform application token issued by the console. If specified, the operation is executed as the user identified by opsUserId or opsUserCode.
	//
	// example:
	//
	// wn_app_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
	AppToken *string `json:"appToken,omitempty" xml:"appToken,omitempty"`
	// The identifier value of the proxy user, which corresponds to the identifier configured in the application credential (winnexo_uid, source_uid, or user attribute code). Specify either this parameter or opsUserId. If both are specified, opsUserId takes precedence.
	//
	// example:
	//
	// alice
	OpsUserCode *string `json:"opsUserCode,omitempty" xml:"opsUserCode,omitempty"`
	// The identifier value of the proxy user, which corresponds to the identifier configured in the application credential (winnexo_uid, source_uid, or user attribute code). Specify either this parameter or opsUserCode. If both are specified, opsUserId takes precedence.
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
	// The ID of the to-do item. Specify either this parameter or workItemId.
	//
	// example:
	//
	// todo_abc123
	TodoId *string `json:"todoId,omitempty" xml:"todoId,omitempty"`
	// The ID of the work item. Used for batch cancellation by source. Specify either this parameter or todoId.
	//
	// example:
	//
	// wi_1
	WorkItemId *string `json:"workItemId,omitempty" xml:"workItemId,omitempty"`
}

func (s CancelTodoRequest) String() string {
	return dara.Prettify(s)
}

func (s CancelTodoRequest) GoString() string {
	return s.String()
}

func (s *CancelTodoRequest) GetAppToken() *string {
	return s.AppToken
}

func (s *CancelTodoRequest) GetOpsUserCode() *string {
	return s.OpsUserCode
}

func (s *CancelTodoRequest) GetOpsUserId() *string {
	return s.OpsUserId
}

func (s *CancelTodoRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *CancelTodoRequest) GetTodoId() *string {
	return s.TodoId
}

func (s *CancelTodoRequest) GetWorkItemId() *string {
	return s.WorkItemId
}

func (s *CancelTodoRequest) SetAppToken(v string) *CancelTodoRequest {
	s.AppToken = &v
	return s
}

func (s *CancelTodoRequest) SetOpsUserCode(v string) *CancelTodoRequest {
	s.OpsUserCode = &v
	return s
}

func (s *CancelTodoRequest) SetOpsUserId(v string) *CancelTodoRequest {
	s.OpsUserId = &v
	return s
}

func (s *CancelTodoRequest) SetTenantId(v string) *CancelTodoRequest {
	s.TenantId = &v
	return s
}

func (s *CancelTodoRequest) SetTodoId(v string) *CancelTodoRequest {
	s.TodoId = &v
	return s
}

func (s *CancelTodoRequest) SetWorkItemId(v string) *CancelTodoRequest {
	s.WorkItemId = &v
	return s
}

func (s *CancelTodoRequest) Validate() error {
	return dara.Validate(s)
}
