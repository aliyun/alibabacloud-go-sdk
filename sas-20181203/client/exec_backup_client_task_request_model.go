// This file is auto-generated, don't edit it. Thanks.
package client

import (
  "github.com/alibabacloud-go/tea/dara"
)

type iExecBackupClientTaskRequest interface {
  dara.Model
  String() string
  GoString() string
  SetExecType(v string) *ExecBackupClientTaskRequest
  GetExecType() *string 
  SetPolicyId(v int64) *ExecBackupClientTaskRequest
  GetPolicyId() *int64 
  SetUuidList(v []*string) *ExecBackupClientTaskRequest
  GetUuidList() []*string 
}

type ExecBackupClientTaskRequest struct {
  // The execution type. Valid values:
  // 
  // - **ExecuteBackupPlan**: Executes a backup.
  // 
  // This parameter is required.
  // 
  // example:
  // 
  // ExecuteBackupPlan
  ExecType *string `json:"ExecType,omitempty" xml:"ExecType,omitempty"`
  // The ID of the policy for which you want to execute the task.
  // 
  // > Call the [DescribeBackupPolicies](~~DescribeBackupPolicies~~) operation to obtain this parameter.
  // 
  // example:
  // 
  // 123
  PolicyId *int64 `json:"PolicyId,omitempty" xml:"PolicyId,omitempty"`
  // The list of UUIDs of the servers on which you want to execute the task.
  // 
  // > Call the [DescribeCloudCenterInstances](~~DescribeCloudCenterInstances~~) operation to obtain this parameter.
  UuidList []*string `json:"UuidList,omitempty" xml:"UuidList,omitempty" type:"Repeated"`
}

func (s ExecBackupClientTaskRequest) String() string {
  return dara.Prettify(s)
}

func (s ExecBackupClientTaskRequest) GoString() string {
  return s.String()
}

func (s *ExecBackupClientTaskRequest) GetExecType() *string  {
  return s.ExecType
}

func (s *ExecBackupClientTaskRequest) GetPolicyId() *int64  {
  return s.PolicyId
}

func (s *ExecBackupClientTaskRequest) GetUuidList() []*string  {
  return s.UuidList
}

func (s *ExecBackupClientTaskRequest) SetExecType(v string) *ExecBackupClientTaskRequest {
  s.ExecType = &v
  return s
}

func (s *ExecBackupClientTaskRequest) SetPolicyId(v int64) *ExecBackupClientTaskRequest {
  s.PolicyId = &v
  return s
}

func (s *ExecBackupClientTaskRequest) SetUuidList(v []*string) *ExecBackupClientTaskRequest {
  s.UuidList = v
  return s
}

func (s *ExecBackupClientTaskRequest) Validate() error {
  return dara.Validate(s)
}

