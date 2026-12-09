// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpgradeBackupClientsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *UpgradeBackupClientsResponseBody
	GetCode() *string
	SetInstanceStatuses(v []*UpgradeBackupClientsResponseBodyInstanceStatuses) *UpgradeBackupClientsResponseBody
	GetInstanceStatuses() []*UpgradeBackupClientsResponseBodyInstanceStatuses
	SetMessage(v string) *UpgradeBackupClientsResponseBody
	GetMessage() *string
	SetRequestId(v string) *UpgradeBackupClientsResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *UpgradeBackupClientsResponseBody
	GetSuccess() *bool
	SetTaskId(v string) *UpgradeBackupClientsResponseBody
	GetTaskId() *string
}

type UpgradeBackupClientsResponseBody struct {
	// The return code. A value of 200 indicates success.
	//
	// example:
	//
	// 200
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// Instance status of the ECS instances. If instance status of an ECS instance does not meet the requirements for installing the client and the request contains more than one InstanceId, this field returns the error message.
	InstanceStatuses []*UpgradeBackupClientsResponseBodyInstanceStatuses `json:"InstanceStatuses,omitempty" xml:"InstanceStatuses,omitempty" type:"Repeated"`
	// The return message. successful is returned for success, and the corresponding error message is returned if an error occurs.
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
	// The ID of the asynchronous task. You can call DescribeTask to obtain the task result.
	//
	// example:
	//
	// t-*********************
	TaskId *string `json:"TaskId,omitempty" xml:"TaskId,omitempty"`
}

func (s UpgradeBackupClientsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s UpgradeBackupClientsResponseBody) GoString() string {
	return s.String()
}

func (s *UpgradeBackupClientsResponseBody) GetCode() *string {
	return s.Code
}

func (s *UpgradeBackupClientsResponseBody) GetInstanceStatuses() []*UpgradeBackupClientsResponseBodyInstanceStatuses {
	return s.InstanceStatuses
}

func (s *UpgradeBackupClientsResponseBody) GetMessage() *string {
	return s.Message
}

func (s *UpgradeBackupClientsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *UpgradeBackupClientsResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *UpgradeBackupClientsResponseBody) GetTaskId() *string {
	return s.TaskId
}

func (s *UpgradeBackupClientsResponseBody) SetCode(v string) *UpgradeBackupClientsResponseBody {
	s.Code = &v
	return s
}

func (s *UpgradeBackupClientsResponseBody) SetInstanceStatuses(v []*UpgradeBackupClientsResponseBodyInstanceStatuses) *UpgradeBackupClientsResponseBody {
	s.InstanceStatuses = v
	return s
}

func (s *UpgradeBackupClientsResponseBody) SetMessage(v string) *UpgradeBackupClientsResponseBody {
	s.Message = &v
	return s
}

func (s *UpgradeBackupClientsResponseBody) SetRequestId(v string) *UpgradeBackupClientsResponseBody {
	s.RequestId = &v
	return s
}

func (s *UpgradeBackupClientsResponseBody) SetSuccess(v bool) *UpgradeBackupClientsResponseBody {
	s.Success = &v
	return s
}

func (s *UpgradeBackupClientsResponseBody) SetTaskId(v string) *UpgradeBackupClientsResponseBody {
	s.TaskId = &v
	return s
}

func (s *UpgradeBackupClientsResponseBody) Validate() error {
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

type UpgradeBackupClientsResponseBodyInstanceStatuses struct {
	// The returned error code. Valid values:
	//
	// - Empty: Indicates success.
	//
	// - **InstanceNotExists**: Indicates that the ECS instance does not exist.
	//
	// - **InstanceNotRunning**: Indicates that the ECS instance is not in the Running state.
	//
	// - **CloudAssistNotRunningOnInstance**: Indicates that Cloud Assistant is unavailable.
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

func (s UpgradeBackupClientsResponseBodyInstanceStatuses) String() string {
	return dara.Prettify(s)
}

func (s UpgradeBackupClientsResponseBodyInstanceStatuses) GoString() string {
	return s.String()
}

func (s *UpgradeBackupClientsResponseBodyInstanceStatuses) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *UpgradeBackupClientsResponseBodyInstanceStatuses) GetInstanceId() *string {
	return s.InstanceId
}

func (s *UpgradeBackupClientsResponseBodyInstanceStatuses) GetValidInstance() *bool {
	return s.ValidInstance
}

func (s *UpgradeBackupClientsResponseBodyInstanceStatuses) SetErrorCode(v string) *UpgradeBackupClientsResponseBodyInstanceStatuses {
	s.ErrorCode = &v
	return s
}

func (s *UpgradeBackupClientsResponseBodyInstanceStatuses) SetInstanceId(v string) *UpgradeBackupClientsResponseBodyInstanceStatuses {
	s.InstanceId = &v
	return s
}

func (s *UpgradeBackupClientsResponseBodyInstanceStatuses) SetValidInstance(v bool) *UpgradeBackupClientsResponseBodyInstanceStatuses {
	s.ValidInstance = &v
	return s
}

func (s *UpgradeBackupClientsResponseBodyInstanceStatuses) Validate() error {
	return dara.Validate(s)
}
