// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAddProtectionEntitiesIntoGroupResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *AddProtectionEntitiesIntoGroupResponseBody
	GetCode() *string
	SetMessage(v string) *AddProtectionEntitiesIntoGroupResponseBody
	GetMessage() *string
	SetRequestId(v string) *AddProtectionEntitiesIntoGroupResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *AddProtectionEntitiesIntoGroupResponseBody
	GetSuccess() *bool
	SetTaskId(v string) *AddProtectionEntitiesIntoGroupResponseBody
	GetTaskId() *string
	SetTaskType(v string) *AddProtectionEntitiesIntoGroupResponseBody
	GetTaskType() *string
}

type AddProtectionEntitiesIntoGroupResponseBody struct {
	// The return code. The value is 200 if the call is successful, or a numeric string representing the error code if the call fails.
	//
	// example:
	//
	// 200
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The return message. The value is successful if the call is successful, or an error description if the call fails.
	//
	// example:
	//
	// successful
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The request ID. The ID is generated and passed through by the POP gateway for troubleshooting.
	//
	// example:
	//
	// 01A20C92-85F8-8883-9741-74FFCEA51C9B
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the call is successful. If the value is false, the gateway maps the response to an API error based on the Code and Message parameters.
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
	// The ID of the asynchronous task created by this operation. Adding protected instances is an asynchronous process. You can call the DescribeDrTasks operation to query the task execution progress.
	//
	// example:
	//
	// t-000kyewg2qg82ywwy28g
	TaskId *string `json:"TaskId,omitempty" xml:"TaskId,omitempty"`
	// The task type. The value is consistent with the asynchronous task created by this operation. Examples: BatchAddInstancesIntoEbsGroupTask (asynchronous cloud disk replication) and BatchAddInstancesIntoCdrGroupTask (continuous replication).
	//
	// example:
	//
	// BatchAddInstancesIntoEbsGroupTask
	TaskType *string `json:"TaskType,omitempty" xml:"TaskType,omitempty"`
}

func (s AddProtectionEntitiesIntoGroupResponseBody) String() string {
	return dara.Prettify(s)
}

func (s AddProtectionEntitiesIntoGroupResponseBody) GoString() string {
	return s.String()
}

func (s *AddProtectionEntitiesIntoGroupResponseBody) GetCode() *string {
	return s.Code
}

func (s *AddProtectionEntitiesIntoGroupResponseBody) GetMessage() *string {
	return s.Message
}

func (s *AddProtectionEntitiesIntoGroupResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *AddProtectionEntitiesIntoGroupResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *AddProtectionEntitiesIntoGroupResponseBody) GetTaskId() *string {
	return s.TaskId
}

func (s *AddProtectionEntitiesIntoGroupResponseBody) GetTaskType() *string {
	return s.TaskType
}

func (s *AddProtectionEntitiesIntoGroupResponseBody) SetCode(v string) *AddProtectionEntitiesIntoGroupResponseBody {
	s.Code = &v
	return s
}

func (s *AddProtectionEntitiesIntoGroupResponseBody) SetMessage(v string) *AddProtectionEntitiesIntoGroupResponseBody {
	s.Message = &v
	return s
}

func (s *AddProtectionEntitiesIntoGroupResponseBody) SetRequestId(v string) *AddProtectionEntitiesIntoGroupResponseBody {
	s.RequestId = &v
	return s
}

func (s *AddProtectionEntitiesIntoGroupResponseBody) SetSuccess(v bool) *AddProtectionEntitiesIntoGroupResponseBody {
	s.Success = &v
	return s
}

func (s *AddProtectionEntitiesIntoGroupResponseBody) SetTaskId(v string) *AddProtectionEntitiesIntoGroupResponseBody {
	s.TaskId = &v
	return s
}

func (s *AddProtectionEntitiesIntoGroupResponseBody) SetTaskType(v string) *AddProtectionEntitiesIntoGroupResponseBody {
	s.TaskType = &v
	return s
}

func (s *AddProtectionEntitiesIntoGroupResponseBody) Validate() error {
	return dara.Validate(s)
}
