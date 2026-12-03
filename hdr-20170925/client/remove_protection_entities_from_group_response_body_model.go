// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRemoveProtectionEntitiesFromGroupResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *RemoveProtectionEntitiesFromGroupResponseBody
	GetCode() *string
	SetMessage(v string) *RemoveProtectionEntitiesFromGroupResponseBody
	GetMessage() *string
	SetRequestId(v string) *RemoveProtectionEntitiesFromGroupResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *RemoveProtectionEntitiesFromGroupResponseBody
	GetSuccess() *bool
	SetTaskId(v string) *RemoveProtectionEntitiesFromGroupResponseBody
	GetTaskId() *string
	SetTaskType(v string) *RemoveProtectionEntitiesFromGroupResponseBody
	GetTaskType() *string
}

type RemoveProtectionEntitiesFromGroupResponseBody struct {
	// The return code. The value is 200 if the call is successful, or a numeric string representing the error code if the call fails.
	//
	// example:
	//
	// 200
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The return message. The value is successful if the call is successful, or the error description if the call fails.
	//
	// example:
	//
	// successful
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The request ID. This ID is generated and passed through by the POP gateway for troubleshooting.
	//
	// example:
	//
	// 01A20C92-85F8-8883-9741-74FFCEA51C9B
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the call is successful. If the value is false, the gateway maps the response to an API error based on the Code and Message parameters.
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
	// The ID of the asynchronous task created by this operation. Removing protected instances is an asynchronous process. You can call the DescribeDrTasks operation to query the task execution progress.
	//
	// example:
	//
	// t-000kyewg2qg82ywwy28g
	TaskId *string `json:"TaskId,omitempty" xml:"TaskId,omitempty"`
	// The task type. The value is consistent with the asynchronous task created by this operation. Examples: BatchRemoveInstancesFromEbsGroupTask (asynchronous cloud disk replication) and BatchRemoveInstancesFromCdrGroupTask (continuous replication).
	//
	// example:
	//
	// BatchRemoveInstancesFromEbsGroupTask
	TaskType *string `json:"TaskType,omitempty" xml:"TaskType,omitempty"`
}

func (s RemoveProtectionEntitiesFromGroupResponseBody) String() string {
	return dara.Prettify(s)
}

func (s RemoveProtectionEntitiesFromGroupResponseBody) GoString() string {
	return s.String()
}

func (s *RemoveProtectionEntitiesFromGroupResponseBody) GetCode() *string {
	return s.Code
}

func (s *RemoveProtectionEntitiesFromGroupResponseBody) GetMessage() *string {
	return s.Message
}

func (s *RemoveProtectionEntitiesFromGroupResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *RemoveProtectionEntitiesFromGroupResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *RemoveProtectionEntitiesFromGroupResponseBody) GetTaskId() *string {
	return s.TaskId
}

func (s *RemoveProtectionEntitiesFromGroupResponseBody) GetTaskType() *string {
	return s.TaskType
}

func (s *RemoveProtectionEntitiesFromGroupResponseBody) SetCode(v string) *RemoveProtectionEntitiesFromGroupResponseBody {
	s.Code = &v
	return s
}

func (s *RemoveProtectionEntitiesFromGroupResponseBody) SetMessage(v string) *RemoveProtectionEntitiesFromGroupResponseBody {
	s.Message = &v
	return s
}

func (s *RemoveProtectionEntitiesFromGroupResponseBody) SetRequestId(v string) *RemoveProtectionEntitiesFromGroupResponseBody {
	s.RequestId = &v
	return s
}

func (s *RemoveProtectionEntitiesFromGroupResponseBody) SetSuccess(v bool) *RemoveProtectionEntitiesFromGroupResponseBody {
	s.Success = &v
	return s
}

func (s *RemoveProtectionEntitiesFromGroupResponseBody) SetTaskId(v string) *RemoveProtectionEntitiesFromGroupResponseBody {
	s.TaskId = &v
	return s
}

func (s *RemoveProtectionEntitiesFromGroupResponseBody) SetTaskType(v string) *RemoveProtectionEntitiesFromGroupResponseBody {
	s.TaskType = &v
	return s
}

func (s *RemoveProtectionEntitiesFromGroupResponseBody) Validate() error {
	return dara.Validate(s)
}
