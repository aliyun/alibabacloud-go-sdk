// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetRdGlobalOnceTaskResultInfoRequest interface {
	dara.Model
	String() string
	GoString() string
	SetTaskName(v string) *GetRdGlobalOnceTaskResultInfoRequest
	GetTaskName() *string
	SetTaskType(v string) *GetRdGlobalOnceTaskResultInfoRequest
	GetTaskType() *string
}

type GetRdGlobalOnceTaskResultInfoRequest struct {
	// The task name. This is the task name passed when the global task is initiated and is used to match the most recent root task record. Valid values:
	//
	// - **RefreshAssets**: Synchronize assets.
	//
	// - **CreateOrUpdateAssetGroup**: Create or update an asset group.
	//
	// - **DeleteGroup**: Delete a group.
	//
	// - **ModifyAssetImportant**: Modify asset importance.
	//
	// - **ModifyTagWithUuid**: Modify asset tags.
	//
	// - **DeleteTagWithUuid**: Delete asset tags.
	//
	// - **ModifyPushAllTask**: Deliver a plug-in task.
	//
	// Other names are passed through as one-time task names.
	//
	// This parameter is required.
	//
	// example:
	//
	// RefreshAssets
	TaskName *string `json:"TaskName,omitempty" xml:"TaskName,omitempty"`
	// The task type. Only **RESOURCE_DIRECTORY_JOB*	- (global task for a resource directory) is supported. Other values return an invalid parameter error.
	//
	// This parameter is required.
	//
	// example:
	//
	// RESOURCE_DIRECTORY_JOB
	TaskType *string `json:"TaskType,omitempty" xml:"TaskType,omitempty"`
}

func (s GetRdGlobalOnceTaskResultInfoRequest) String() string {
	return dara.Prettify(s)
}

func (s GetRdGlobalOnceTaskResultInfoRequest) GoString() string {
	return s.String()
}

func (s *GetRdGlobalOnceTaskResultInfoRequest) GetTaskName() *string {
	return s.TaskName
}

func (s *GetRdGlobalOnceTaskResultInfoRequest) GetTaskType() *string {
	return s.TaskType
}

func (s *GetRdGlobalOnceTaskResultInfoRequest) SetTaskName(v string) *GetRdGlobalOnceTaskResultInfoRequest {
	s.TaskName = &v
	return s
}

func (s *GetRdGlobalOnceTaskResultInfoRequest) SetTaskType(v string) *GetRdGlobalOnceTaskResultInfoRequest {
	s.TaskType = &v
	return s
}

func (s *GetRdGlobalOnceTaskResultInfoRequest) Validate() error {
	return dara.Validate(s)
}
