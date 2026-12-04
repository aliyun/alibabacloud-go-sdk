// This file is auto-generated, don't edit it. Thanks.
package client

import (
  "github.com/alibabacloud-go/tea/dara"
)

type iExecuteScheduledTaskResponseBody interface {
  dara.Model
  String() string
  GoString() string
  SetCode(v string) *ExecuteScheduledTaskResponseBody
  GetCode() *string 
  SetExecutionId(v string) *ExecuteScheduledTaskResponseBody
  GetExecutionId() *string 
  SetMessage(v string) *ExecuteScheduledTaskResponseBody
  GetMessage() *string 
  SetRequestId(v string) *ExecuteScheduledTaskResponseBody
  GetRequestId() *string 
  SetTaskExecution(v *ExecuteScheduledTaskResponseBodyTaskExecution) *ExecuteScheduledTaskResponseBody
  GetTaskExecution() *ExecuteScheduledTaskResponseBodyTaskExecution 
}

type ExecuteScheduledTaskResponseBody struct {
  // The business status code. A value of 200 indicates success, and other values indicate backend error codes.
  // 
  // example:
  // 
  // 200
  Code *string `json:"code,omitempty" xml:"code,omitempty"`
  // The execution record ID.
  // 
  // example:
  // 
  // exampleExecutionId
  ExecutionId *string `json:"executionId,omitempty" xml:"executionId,omitempty"`
  // The error description. This field is empty if the request is successful.
  // 
  // example:
  // 
  // ok
  Message *string `json:"message,omitempty" xml:"message,omitempty"`
  // The request tracking ID.
  // 
  // example:
  // 
  // 019FF406-1B10-0065-A97D-2D1920C2A03D
  RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
  // The task execution metadata. This metadata can be passed through to the Chat pipeline to continue execution.
  TaskExecution *ExecuteScheduledTaskResponseBodyTaskExecution `json:"taskExecution,omitempty" xml:"taskExecution,omitempty" type:"Struct"`
}

func (s ExecuteScheduledTaskResponseBody) String() string {
  return dara.Prettify(s)
}

func (s ExecuteScheduledTaskResponseBody) GoString() string {
  return s.String()
}

func (s *ExecuteScheduledTaskResponseBody) GetCode() *string  {
  return s.Code
}

func (s *ExecuteScheduledTaskResponseBody) GetExecutionId() *string  {
  return s.ExecutionId
}

func (s *ExecuteScheduledTaskResponseBody) GetMessage() *string  {
  return s.Message
}

func (s *ExecuteScheduledTaskResponseBody) GetRequestId() *string  {
  return s.RequestId
}

func (s *ExecuteScheduledTaskResponseBody) GetTaskExecution() *ExecuteScheduledTaskResponseBodyTaskExecution  {
  return s.TaskExecution
}

func (s *ExecuteScheduledTaskResponseBody) SetCode(v string) *ExecuteScheduledTaskResponseBody {
  s.Code = &v
  return s
}

func (s *ExecuteScheduledTaskResponseBody) SetExecutionId(v string) *ExecuteScheduledTaskResponseBody {
  s.ExecutionId = &v
  return s
}

func (s *ExecuteScheduledTaskResponseBody) SetMessage(v string) *ExecuteScheduledTaskResponseBody {
  s.Message = &v
  return s
}

func (s *ExecuteScheduledTaskResponseBody) SetRequestId(v string) *ExecuteScheduledTaskResponseBody {
  s.RequestId = &v
  return s
}

func (s *ExecuteScheduledTaskResponseBody) SetTaskExecution(v *ExecuteScheduledTaskResponseBodyTaskExecution) *ExecuteScheduledTaskResponseBody {
  s.TaskExecution = v
  return s
}

func (s *ExecuteScheduledTaskResponseBody) Validate() error {
  if s.TaskExecution != nil {
    if err := s.TaskExecution.Validate(); err != nil {
      return err
    }
  }
  return nil
}

type ExecuteScheduledTaskResponseBodyTaskExecution struct {
  // The AUTO preference for the task.
  // 
  // example:
  // 
  // none
  AutoPreference *string `json:"autoPreference,omitempty" xml:"autoPreference,omitempty"`
  // The billing ID used for the Chat callback to end billing. The format is BL-{tenantId}-{32-character hexadecimal string}. This field may be empty.
  // 
  // example:
  // 
  // BL-10000-0123456789abcdef0123456789abcdef
  BillingId *string `json:"billingId,omitempty" xml:"billingId,omitempty"`
  // The ID of the collaboration group to which the task belongs. An empty value indicates a personal task.
  // 
  // example:
  // 
  // exampleCollaborationGroupId
  CollaborationGroupId *string `json:"collaborationGroupId,omitempty" xml:"collaborationGroupId,omitempty"`
  // Indicates whether web search is enabled.
  EnableWebSearch *bool `json:"enableWebSearch,omitempty" xml:"enableWebSearch,omitempty"`
  // The execution record ID.
  // 
  // example:
  // 
  // exampleExecutionId
  ExecutionId *string `json:"executionId,omitempty" xml:"executionId,omitempty"`
  // The execution model tier. Valid values: flagship, standard, and quick.
  // 
  // example:
  // 
  // auto
  Model *string `json:"model,omitempty" xml:"model,omitempty"`
  // The list of digital employee names.
  OperatingObjectName []*string `json:"operatingObjectName,omitempty" xml:"operatingObjectName,omitempty" type:"Repeated"`
  // The list of associated skill codes.
  SkillCodes []*string `json:"skillCodes,omitempty" xml:"skillCodes,omitempty" type:"Repeated"`
  // The task ID.
  // 
  // example:
  // 
  // exampleTaskId
  TaskId *string `json:"taskId,omitempty" xml:"taskId,omitempty"`
  // The task name.
  // 
  // example:
  // 
  // Daily Sales Data Summary
  TaskName *string `json:"taskName,omitempty" xml:"taskName,omitempty"`
  // The task understanding content.
  // 
  // example:
  // 
  // Summarize daily sales data and generate a report
  TaskUnderstand *string `json:"taskUnderstand,omitempty" xml:"taskUnderstand,omitempty"`
  // The ID of the tenant to which the task belongs.
  // 
  // example:
  // 
  // 10000
  TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
  // The ID of the user who owns the task.
  // 
  // example:
  // 
  // 10001
  UserId *string `json:"userId,omitempty" xml:"userId,omitempty"`
}

func (s ExecuteScheduledTaskResponseBodyTaskExecution) String() string {
  return dara.Prettify(s)
}

func (s ExecuteScheduledTaskResponseBodyTaskExecution) GoString() string {
  return s.String()
}

func (s *ExecuteScheduledTaskResponseBodyTaskExecution) GetAutoPreference() *string  {
  return s.AutoPreference
}

func (s *ExecuteScheduledTaskResponseBodyTaskExecution) GetBillingId() *string  {
  return s.BillingId
}

func (s *ExecuteScheduledTaskResponseBodyTaskExecution) GetCollaborationGroupId() *string  {
  return s.CollaborationGroupId
}

func (s *ExecuteScheduledTaskResponseBodyTaskExecution) GetEnableWebSearch() *bool  {
  return s.EnableWebSearch
}

func (s *ExecuteScheduledTaskResponseBodyTaskExecution) GetExecutionId() *string  {
  return s.ExecutionId
}

func (s *ExecuteScheduledTaskResponseBodyTaskExecution) GetModel() *string  {
  return s.Model
}

func (s *ExecuteScheduledTaskResponseBodyTaskExecution) GetOperatingObjectName() []*string  {
  return s.OperatingObjectName
}

func (s *ExecuteScheduledTaskResponseBodyTaskExecution) GetSkillCodes() []*string  {
  return s.SkillCodes
}

func (s *ExecuteScheduledTaskResponseBodyTaskExecution) GetTaskId() *string  {
  return s.TaskId
}

func (s *ExecuteScheduledTaskResponseBodyTaskExecution) GetTaskName() *string  {
  return s.TaskName
}

func (s *ExecuteScheduledTaskResponseBodyTaskExecution) GetTaskUnderstand() *string  {
  return s.TaskUnderstand
}

func (s *ExecuteScheduledTaskResponseBodyTaskExecution) GetTenantId() *string  {
  return s.TenantId
}

func (s *ExecuteScheduledTaskResponseBodyTaskExecution) GetUserId() *string  {
  return s.UserId
}

func (s *ExecuteScheduledTaskResponseBodyTaskExecution) SetAutoPreference(v string) *ExecuteScheduledTaskResponseBodyTaskExecution {
  s.AutoPreference = &v
  return s
}

func (s *ExecuteScheduledTaskResponseBodyTaskExecution) SetBillingId(v string) *ExecuteScheduledTaskResponseBodyTaskExecution {
  s.BillingId = &v
  return s
}

func (s *ExecuteScheduledTaskResponseBodyTaskExecution) SetCollaborationGroupId(v string) *ExecuteScheduledTaskResponseBodyTaskExecution {
  s.CollaborationGroupId = &v
  return s
}

func (s *ExecuteScheduledTaskResponseBodyTaskExecution) SetEnableWebSearch(v bool) *ExecuteScheduledTaskResponseBodyTaskExecution {
  s.EnableWebSearch = &v
  return s
}

func (s *ExecuteScheduledTaskResponseBodyTaskExecution) SetExecutionId(v string) *ExecuteScheduledTaskResponseBodyTaskExecution {
  s.ExecutionId = &v
  return s
}

func (s *ExecuteScheduledTaskResponseBodyTaskExecution) SetModel(v string) *ExecuteScheduledTaskResponseBodyTaskExecution {
  s.Model = &v
  return s
}

func (s *ExecuteScheduledTaskResponseBodyTaskExecution) SetOperatingObjectName(v []*string) *ExecuteScheduledTaskResponseBodyTaskExecution {
  s.OperatingObjectName = v
  return s
}

func (s *ExecuteScheduledTaskResponseBodyTaskExecution) SetSkillCodes(v []*string) *ExecuteScheduledTaskResponseBodyTaskExecution {
  s.SkillCodes = v
  return s
}

func (s *ExecuteScheduledTaskResponseBodyTaskExecution) SetTaskId(v string) *ExecuteScheduledTaskResponseBodyTaskExecution {
  s.TaskId = &v
  return s
}

func (s *ExecuteScheduledTaskResponseBodyTaskExecution) SetTaskName(v string) *ExecuteScheduledTaskResponseBodyTaskExecution {
  s.TaskName = &v
  return s
}

func (s *ExecuteScheduledTaskResponseBodyTaskExecution) SetTaskUnderstand(v string) *ExecuteScheduledTaskResponseBodyTaskExecution {
  s.TaskUnderstand = &v
  return s
}

func (s *ExecuteScheduledTaskResponseBodyTaskExecution) SetTenantId(v string) *ExecuteScheduledTaskResponseBodyTaskExecution {
  s.TenantId = &v
  return s
}

func (s *ExecuteScheduledTaskResponseBodyTaskExecution) SetUserId(v string) *ExecuteScheduledTaskResponseBodyTaskExecution {
  s.UserId = &v
  return s
}

func (s *ExecuteScheduledTaskResponseBodyTaskExecution) Validate() error {
  return dara.Validate(s)
}

