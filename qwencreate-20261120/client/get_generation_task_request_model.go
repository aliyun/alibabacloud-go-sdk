// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetGenerationTaskRequest interface {
	dara.Model
	String() string
	GoString() string
	SetTaskId(v string) *GetGenerationTaskRequest
	GetTaskId() *string
}

type GetGenerationTaskRequest struct {
	// The ID of the task to query. Obtain this value from the data.taskId field returned by the CreateVideoTask or CreateViralReplicaTask operation. This parameter is passed once as a URL query parameter. You can only query tasks that belong to the Alibaba Cloud account.
	//
	// This parameter is required.
	//
	// example:
	//
	// tsk_8a7247f39b2c4d80a6e51c70fd93b142
	TaskId *string `json:"taskId,omitempty" xml:"taskId,omitempty"`
}

func (s GetGenerationTaskRequest) String() string {
	return dara.Prettify(s)
}

func (s GetGenerationTaskRequest) GoString() string {
	return s.String()
}

func (s *GetGenerationTaskRequest) GetTaskId() *string {
	return s.TaskId
}

func (s *GetGenerationTaskRequest) SetTaskId(v string) *GetGenerationTaskRequest {
	s.TaskId = &v
	return s
}

func (s *GetGenerationTaskRequest) Validate() error {
	return dara.Validate(s)
}
