// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetTestingTaskRequest interface {
	dara.Model
	String() string
	GoString() string
	SetTaskId(v string) *GetTestingTaskRequest
	GetTaskId() *string
	SetWorkspaceId(v string) *GetTestingTaskRequest
	GetWorkspaceId() *string
}

type GetTestingTaskRequest struct {
	// 任务 ID。
	//
	// This parameter is required.
	//
	// example:
	//
	// f627f57a-8eda-5120-aa65-a5548a5e21f1
	TaskId *string `json:"TaskId,omitempty" xml:"TaskId,omitempty"`
	// 工作空间 ID。使用目标工作空间的标识，可从 ListWorkspaces 的返回结果获取。
	//
	// This parameter is required.
	//
	// example:
	//
	// de608ced-5ecb-5e84-bb6a-ce3147af80f9
	WorkspaceId *string `json:"WorkspaceId,omitempty" xml:"WorkspaceId,omitempty"`
}

func (s GetTestingTaskRequest) String() string {
	return dara.Prettify(s)
}

func (s GetTestingTaskRequest) GoString() string {
	return s.String()
}

func (s *GetTestingTaskRequest) GetTaskId() *string {
	return s.TaskId
}

func (s *GetTestingTaskRequest) GetWorkspaceId() *string {
	return s.WorkspaceId
}

func (s *GetTestingTaskRequest) SetTaskId(v string) *GetTestingTaskRequest {
	s.TaskId = &v
	return s
}

func (s *GetTestingTaskRequest) SetWorkspaceId(v string) *GetTestingTaskRequest {
	s.WorkspaceId = &v
	return s
}

func (s *GetTestingTaskRequest) Validate() error {
	return dara.Validate(s)
}
