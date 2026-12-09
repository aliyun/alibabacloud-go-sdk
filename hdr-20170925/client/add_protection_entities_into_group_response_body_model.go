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
	SetEntityIds(v string) *AddProtectionEntitiesIntoGroupResponseBody
	GetEntityIds() *string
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
	// The return code. The value is 200 if the call is successful, or a numeric string corresponding to the error code if the call fails.
	//
	// example:
	//
	// 200
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// Instance IDs of the created protected instances. Separate multiple IDs with commas. The order of instance IDs is the same as that of the InstanceIds request parameter. The protected instances are in the preparing state. You can call the DescribeProtectionEntities operation to query the status convergence.
	//
	// example:
	//
	// pi-0000000000000000001,pi-0000000000000000002
	EntityIds *string `json:"EntityIds,omitempty" xml:"EntityIds,omitempty"`
	// The return message. The value is successful if the call is successful, or the error description if the call fails.
	//
	// example:
	//
	// successful
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The request ID. It is generated and passed through by the POP gateway for troubleshooting.
	//
	// example:
	//
	// 01A20C92-85F8-8883-9741-74FFCEA51C9B
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the call was successful. If the value is false, the gateway maps the error to an API error based on the Code and Message parameters.
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
	// The ID of the asynchronous task created by this operation. Adding protected instances is an asynchronous process. You can call the DescribeDrTasks operation to query the task progress.
	//
	// example:
	//
	// t-000kyewg2qg82ywwy28g
	TaskId *string `json:"TaskId,omitempty" xml:"TaskId,omitempty"`
	// The task type, which is consistent with the asynchronous task created by this operation. Examples: BatchAddInstancesIntoEbsGroupTask (asynchronous replication for cloud disks) and BatchAddInstancesIntoCdrGroupTask (continuous replication).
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

func (s *AddProtectionEntitiesIntoGroupResponseBody) GetEntityIds() *string {
	return s.EntityIds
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

func (s *AddProtectionEntitiesIntoGroupResponseBody) SetEntityIds(v string) *AddProtectionEntitiesIntoGroupResponseBody {
	s.EntityIds = &v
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
