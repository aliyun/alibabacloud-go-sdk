// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUninstallBackupClientsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *UninstallBackupClientsResponseBody
	GetCode() *string
	SetInstanceStatuses(v []*UninstallBackupClientsResponseBodyInstanceStatuses) *UninstallBackupClientsResponseBody
	GetInstanceStatuses() []*UninstallBackupClientsResponseBodyInstanceStatuses
	SetMessage(v string) *UninstallBackupClientsResponseBody
	GetMessage() *string
	SetRequestId(v string) *UninstallBackupClientsResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *UninstallBackupClientsResponseBody
	GetSuccess() *bool
	SetTaskId(v string) *UninstallBackupClientsResponseBody
	GetTaskId() *string
}

type UninstallBackupClientsResponseBody struct {
	// The return code. A value of 200 indicates success.
	//
	// example:
	//
	// 200
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The ECS instance statuses.
	InstanceStatuses []*UninstallBackupClientsResponseBodyInstanceStatuses `json:"InstanceStatuses,omitempty" xml:"InstanceStatuses,omitempty" type:"Repeated"`
	// The returned message. successful is returned if the request is successful. If an error occurs, the corresponding error message is returned.
	//
	// example:
	//
	// successful
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 473469C7-AA6F-4DC5-B3DB-A3DC0DE3C83E
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the request is successful. Valid values:
	//
	// - true: The request is successful.
	//
	// - false: The request fails.
	//
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
	// The ID of the asynchronous task. You can call the DescribeTask operation to obtain the task result.
	//
	// example:
	//
	// t-*********************
	TaskId *string `json:"TaskId,omitempty" xml:"TaskId,omitempty"`
}

func (s UninstallBackupClientsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s UninstallBackupClientsResponseBody) GoString() string {
	return s.String()
}

func (s *UninstallBackupClientsResponseBody) GetCode() *string {
	return s.Code
}

func (s *UninstallBackupClientsResponseBody) GetInstanceStatuses() []*UninstallBackupClientsResponseBodyInstanceStatuses {
	return s.InstanceStatuses
}

func (s *UninstallBackupClientsResponseBody) GetMessage() *string {
	return s.Message
}

func (s *UninstallBackupClientsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *UninstallBackupClientsResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *UninstallBackupClientsResponseBody) GetTaskId() *string {
	return s.TaskId
}

func (s *UninstallBackupClientsResponseBody) SetCode(v string) *UninstallBackupClientsResponseBody {
	s.Code = &v
	return s
}

func (s *UninstallBackupClientsResponseBody) SetInstanceStatuses(v []*UninstallBackupClientsResponseBodyInstanceStatuses) *UninstallBackupClientsResponseBody {
	s.InstanceStatuses = v
	return s
}

func (s *UninstallBackupClientsResponseBody) SetMessage(v string) *UninstallBackupClientsResponseBody {
	s.Message = &v
	return s
}

func (s *UninstallBackupClientsResponseBody) SetRequestId(v string) *UninstallBackupClientsResponseBody {
	s.RequestId = &v
	return s
}

func (s *UninstallBackupClientsResponseBody) SetSuccess(v bool) *UninstallBackupClientsResponseBody {
	s.Success = &v
	return s
}

func (s *UninstallBackupClientsResponseBody) SetTaskId(v string) *UninstallBackupClientsResponseBody {
	s.TaskId = &v
	return s
}

func (s *UninstallBackupClientsResponseBody) Validate() error {
	if s.InstanceStatuses != nil {
		for _, item := range s.InstanceStatuses {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type UninstallBackupClientsResponseBodyInstanceStatuses struct {
	// The returned error code. Valid values:
	//
	// - Empty: The request is successful.
	//
	// - **InstanceNotExists**: The ECS instance does not exist.
	//
	// - **InstanceNotRunning**: The ECS instance is not in the Running state.
	//
	// - **CloudAssistNotRunningOnInstance**: Cloud Assistant is unavailable.
	//
	// example:
	//
	// InstanceNotExists
	ErrorCode *string `json:"ErrorCode,omitempty" xml:"ErrorCode,omitempty"`
	// The ECS instance ID.
	//
	// example:
	//
	// i-0xi5w***v3j3bh2gj5
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// Indicates whether the backup client can be installed on the ECS instance. Valid values:
	//
	// - true: The backup client can be installed.
	//
	// - false: The backup client cannot be installed.
	//
	// example:
	//
	// true
	ValidInstance *bool `json:"ValidInstance,omitempty" xml:"ValidInstance,omitempty"`
}

func (s UninstallBackupClientsResponseBodyInstanceStatuses) String() string {
	return dara.Prettify(s)
}

func (s UninstallBackupClientsResponseBodyInstanceStatuses) GoString() string {
	return s.String()
}

func (s *UninstallBackupClientsResponseBodyInstanceStatuses) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *UninstallBackupClientsResponseBodyInstanceStatuses) GetInstanceId() *string {
	return s.InstanceId
}

func (s *UninstallBackupClientsResponseBodyInstanceStatuses) GetValidInstance() *bool {
	return s.ValidInstance
}

func (s *UninstallBackupClientsResponseBodyInstanceStatuses) SetErrorCode(v string) *UninstallBackupClientsResponseBodyInstanceStatuses {
	s.ErrorCode = &v
	return s
}

func (s *UninstallBackupClientsResponseBodyInstanceStatuses) SetInstanceId(v string) *UninstallBackupClientsResponseBodyInstanceStatuses {
	s.InstanceId = &v
	return s
}

func (s *UninstallBackupClientsResponseBodyInstanceStatuses) SetValidInstance(v bool) *UninstallBackupClientsResponseBodyInstanceStatuses {
	s.ValidInstance = &v
	return s
}

func (s *UninstallBackupClientsResponseBodyInstanceStatuses) Validate() error {
	return dara.Validate(s)
}
