// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetScheduledTaskExecutionRecordsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAppToken(v string) *GetScheduledTaskExecutionRecordsRequest
	GetAppToken() *string
	SetCollaborationGroupId(v string) *GetScheduledTaskExecutionRecordsRequest
	GetCollaborationGroupId() *string
	SetInitiatorUserId(v string) *GetScheduledTaskExecutionRecordsRequest
	GetInitiatorUserId() *string
	SetOpsUserCode(v string) *GetScheduledTaskExecutionRecordsRequest
	GetOpsUserCode() *string
	SetOpsUserId(v string) *GetScheduledTaskExecutionRecordsRequest
	GetOpsUserId() *string
	SetPage(v int32) *GetScheduledTaskExecutionRecordsRequest
	GetPage() *int32
	SetPageSize(v int32) *GetScheduledTaskExecutionRecordsRequest
	GetPageSize() *int32
	SetStatus(v string) *GetScheduledTaskExecutionRecordsRequest
	GetStatus() *string
	SetTaskId(v string) *GetScheduledTaskExecutionRecordsRequest
	GetTaskId() *string
	SetTenantId(v string) *GetScheduledTaskExecutionRecordsRequest
	GetTenantId() *string
}

type GetScheduledTaskExecutionRecordsRequest struct {
	// The platform application token issued by the console. If you pass this parameter, the operation is performed as the user specified by opsUserId or opsUserCode.
	//
	// example:
	//
	// wn_app_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
	AppToken *string `json:"appToken,omitempty" xml:"appToken,omitempty"`
	// The ID of the collaboration group to which the task belongs, such as cg_101. If you pass this parameter, a group space task is created, and the caller must be a valid group member. If this parameter is empty, a personal task is created.
	//
	// example:
	//
	// 1112
	CollaborationGroupId *string `json:"collaborationGroupId,omitempty" xml:"collaborationGroupId,omitempty"`
	// The business status code. A value of 200 indicates success. A failure returns a backend error code, such as ERR.	- or InvalidParameter.*.
	//
	// example:
	//
	// 5
	InitiatorUserId *string `json:"initiatorUserId,omitempty" xml:"initiatorUserId,omitempty"`
	// The proxy user identifier value, which corresponds to the identifier configured in the application credential (winnexo_uid, source_uid, or user attribute code). Pass either this parameter or opsUserId. If both are passed, opsUserId takes precedence.
	//
	// example:
	//
	// alice
	OpsUserCode *string `json:"opsUserCode,omitempty" xml:"opsUserCode,omitempty"`
	// The proxy user identifier value, which corresponds to the identifier configured in the application credential (winnexo_uid, source_uid, or user attribute code). Pass either this parameter or opsUserCode. If both are passed, opsUserId takes precedence.
	//
	// example:
	//
	// 10001
	OpsUserId *string `json:"opsUserId,omitempty" xml:"opsUserId,omitempty"`
	// The page number. Default value: 1. Minimum value: 1. Maximum value: 200.
	//
	// example:
	//
	// 1
	Page *int32 `json:"page,omitempty" xml:"page,omitempty"`
	// The number of records per page.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"pageSize,omitempty" xml:"pageSize,omitempty"`
	// The initiator filter by platform user ID. The scope is the executor of the record. For manual execution, the executor is the user who triggers the task. For automatic execution, the executor is the task creator. To view only the tasks you initiated, pass the current user ID.
	//
	// example:
	//
	// failed
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// The execution status filter in lowercase. Valid values: pending (queued), running (executing), success (successful), failed (failed), timeout (timed out), and cancelled (cancelled). If you do not pass this parameter, no filtering is applied. If you pass this parameter, future planned items are not generated.
	//
	// example:
	//
	// exampleTaskId
	TaskId *string `json:"taskId,omitempty" xml:"taskId,omitempty"`
	// The ID of the effective tenant.
	//
	// example:
	//
	// 10000
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
}

func (s GetScheduledTaskExecutionRecordsRequest) String() string {
	return dara.Prettify(s)
}

func (s GetScheduledTaskExecutionRecordsRequest) GoString() string {
	return s.String()
}

func (s *GetScheduledTaskExecutionRecordsRequest) GetAppToken() *string {
	return s.AppToken
}

func (s *GetScheduledTaskExecutionRecordsRequest) GetCollaborationGroupId() *string {
	return s.CollaborationGroupId
}

func (s *GetScheduledTaskExecutionRecordsRequest) GetInitiatorUserId() *string {
	return s.InitiatorUserId
}

func (s *GetScheduledTaskExecutionRecordsRequest) GetOpsUserCode() *string {
	return s.OpsUserCode
}

func (s *GetScheduledTaskExecutionRecordsRequest) GetOpsUserId() *string {
	return s.OpsUserId
}

func (s *GetScheduledTaskExecutionRecordsRequest) GetPage() *int32 {
	return s.Page
}

func (s *GetScheduledTaskExecutionRecordsRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *GetScheduledTaskExecutionRecordsRequest) GetStatus() *string {
	return s.Status
}

func (s *GetScheduledTaskExecutionRecordsRequest) GetTaskId() *string {
	return s.TaskId
}

func (s *GetScheduledTaskExecutionRecordsRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *GetScheduledTaskExecutionRecordsRequest) SetAppToken(v string) *GetScheduledTaskExecutionRecordsRequest {
	s.AppToken = &v
	return s
}

func (s *GetScheduledTaskExecutionRecordsRequest) SetCollaborationGroupId(v string) *GetScheduledTaskExecutionRecordsRequest {
	s.CollaborationGroupId = &v
	return s
}

func (s *GetScheduledTaskExecutionRecordsRequest) SetInitiatorUserId(v string) *GetScheduledTaskExecutionRecordsRequest {
	s.InitiatorUserId = &v
	return s
}

func (s *GetScheduledTaskExecutionRecordsRequest) SetOpsUserCode(v string) *GetScheduledTaskExecutionRecordsRequest {
	s.OpsUserCode = &v
	return s
}

func (s *GetScheduledTaskExecutionRecordsRequest) SetOpsUserId(v string) *GetScheduledTaskExecutionRecordsRequest {
	s.OpsUserId = &v
	return s
}

func (s *GetScheduledTaskExecutionRecordsRequest) SetPage(v int32) *GetScheduledTaskExecutionRecordsRequest {
	s.Page = &v
	return s
}

func (s *GetScheduledTaskExecutionRecordsRequest) SetPageSize(v int32) *GetScheduledTaskExecutionRecordsRequest {
	s.PageSize = &v
	return s
}

func (s *GetScheduledTaskExecutionRecordsRequest) SetStatus(v string) *GetScheduledTaskExecutionRecordsRequest {
	s.Status = &v
	return s
}

func (s *GetScheduledTaskExecutionRecordsRequest) SetTaskId(v string) *GetScheduledTaskExecutionRecordsRequest {
	s.TaskId = &v
	return s
}

func (s *GetScheduledTaskExecutionRecordsRequest) SetTenantId(v string) *GetScheduledTaskExecutionRecordsRequest {
	s.TenantId = &v
	return s
}

func (s *GetScheduledTaskExecutionRecordsRequest) Validate() error {
	return dara.Validate(s)
}
