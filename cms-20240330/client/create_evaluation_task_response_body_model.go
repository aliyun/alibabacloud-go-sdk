// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateEvaluationTaskResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *CreateEvaluationTaskResponseBody
	GetRequestId() *string
	SetStatus(v string) *CreateEvaluationTaskResponseBody
	GetStatus() *string
	SetTaskId(v string) *CreateEvaluationTaskResponseBody
	GetTaskId() *string
}

type CreateEvaluationTaskResponseBody struct {
	// Id of the request
	//
	// example:
	//
	// 12A345B6-7890-412C-A123-45D678EF9A0B
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// The status information returned when the evaluation task is created. The example value `Pending` indicates that the task is pending.
	//
	// example:
	//
	// Pending
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// The ID of the newly created evaluation task, which can be used as the taskId when querying the task details.
	//
	// example:
	//
	// demo-task-27b495e163a80c2df7be4951638acdfb
	TaskId *string `json:"taskId,omitempty" xml:"taskId,omitempty"`
}

func (s CreateEvaluationTaskResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CreateEvaluationTaskResponseBody) GoString() string {
	return s.String()
}

func (s *CreateEvaluationTaskResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CreateEvaluationTaskResponseBody) GetStatus() *string {
	return s.Status
}

func (s *CreateEvaluationTaskResponseBody) GetTaskId() *string {
	return s.TaskId
}

func (s *CreateEvaluationTaskResponseBody) SetRequestId(v string) *CreateEvaluationTaskResponseBody {
	s.RequestId = &v
	return s
}

func (s *CreateEvaluationTaskResponseBody) SetStatus(v string) *CreateEvaluationTaskResponseBody {
	s.Status = &v
	return s
}

func (s *CreateEvaluationTaskResponseBody) SetTaskId(v string) *CreateEvaluationTaskResponseBody {
	s.TaskId = &v
	return s
}

func (s *CreateEvaluationTaskResponseBody) Validate() error {
	return dara.Validate(s)
}
