// This file is auto-generated, don't edit it. Thanks.
package client

import (
  "github.com/alibabacloud-go/tea/dara"
)

type iExecuteScheduledTaskRequest interface {
  dara.Model
  String() string
  GoString() string
  SetAppToken(v string) *ExecuteScheduledTaskRequest
  GetAppToken() *string 
  SetOpsUserCode(v string) *ExecuteScheduledTaskRequest
  GetOpsUserCode() *string 
  SetOpsUserId(v string) *ExecuteScheduledTaskRequest
  GetOpsUserId() *string 
  SetTaskId(v string) *ExecuteScheduledTaskRequest
  GetTaskId() *string 
  SetTenantId(v string) *ExecuteScheduledTaskRequest
  GetTenantId() *string 
}

type ExecuteScheduledTaskRequest struct {
  // The platform application token issued by the console. If specified, the task is executed as the user identified by opsUserId or opsUserCode.
  // 
  // example:
  // 
  // wn_app_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
  AppToken *string `json:"appToken,omitempty" xml:"appToken,omitempty"`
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
  // The task ID.
  // 
  // This parameter is required.
  // 
  // example:
  // 
  // exampleTaskId
  TaskId *string `json:"taskId,omitempty" xml:"taskId,omitempty"`
  // The tenant ID. This is a common parameter. If not specified, the default tenant of the caller is used.
  // 
  // example:
  // 
  // 10000
  TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
}

func (s ExecuteScheduledTaskRequest) String() string {
  return dara.Prettify(s)
}

func (s ExecuteScheduledTaskRequest) GoString() string {
  return s.String()
}

func (s *ExecuteScheduledTaskRequest) GetAppToken() *string  {
  return s.AppToken
}

func (s *ExecuteScheduledTaskRequest) GetOpsUserCode() *string  {
  return s.OpsUserCode
}

func (s *ExecuteScheduledTaskRequest) GetOpsUserId() *string  {
  return s.OpsUserId
}

func (s *ExecuteScheduledTaskRequest) GetTaskId() *string  {
  return s.TaskId
}

func (s *ExecuteScheduledTaskRequest) GetTenantId() *string  {
  return s.TenantId
}

func (s *ExecuteScheduledTaskRequest) SetAppToken(v string) *ExecuteScheduledTaskRequest {
  s.AppToken = &v
  return s
}

func (s *ExecuteScheduledTaskRequest) SetOpsUserCode(v string) *ExecuteScheduledTaskRequest {
  s.OpsUserCode = &v
  return s
}

func (s *ExecuteScheduledTaskRequest) SetOpsUserId(v string) *ExecuteScheduledTaskRequest {
  s.OpsUserId = &v
  return s
}

func (s *ExecuteScheduledTaskRequest) SetTaskId(v string) *ExecuteScheduledTaskRequest {
  s.TaskId = &v
  return s
}

func (s *ExecuteScheduledTaskRequest) SetTenantId(v string) *ExecuteScheduledTaskRequest {
  s.TenantId = &v
  return s
}

func (s *ExecuteScheduledTaskRequest) Validate() error {
  return dara.Validate(s)
}

