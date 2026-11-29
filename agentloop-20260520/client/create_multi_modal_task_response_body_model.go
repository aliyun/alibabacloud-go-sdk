// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateMultiModalTaskResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetMsg(v string) *CreateMultiModalTaskResponseBody
	GetMsg() *string
	SetScore(v float32) *CreateMultiModalTaskResponseBody
	GetScore() *float32
	SetTaskId(v string) *CreateMultiModalTaskResponseBody
	GetTaskId() *string
	SetTaskName(v string) *CreateMultiModalTaskResponseBody
	GetTaskName() *string
}

type CreateMultiModalTaskResponseBody struct {
	// The evaluation message. It is the description returned by the backend upon success, or the customer-visible error message upon failure.
	//
	// example:
	//
	// The image is complete and the inspection is passed
	Msg *string `json:"msg,omitempty" xml:"msg,omitempty"`
	// The score, ranging from 0 to 1. It is null when the evaluation fails. If the backend returns a percentage score greater than 1, it is converted to score/100 and rounded to a maximum of 4 decimal places.
	//
	// example:
	//
	// 1
	Score *float32 `json:"score,omitempty" xml:"score,omitempty"`
	// The task ID, in the format of eval-task-<32hex>. It can be used for tracing in the console or query API. It is null if the failure occurs before the task is created.
	//
	// example:
	//
	// eval-task-0123456789abcdef0123456789abcdef
	TaskId *string `json:"taskId,omitempty" xml:"taskId,omitempty"`
	// The task name used for this call. It is also returned upon failure if the request body has been parsed.
	//
	// example:
	//
	// agentloop-media-process
	TaskName *string `json:"taskName,omitempty" xml:"taskName,omitempty"`
}

func (s CreateMultiModalTaskResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CreateMultiModalTaskResponseBody) GoString() string {
	return s.String()
}

func (s *CreateMultiModalTaskResponseBody) GetMsg() *string {
	return s.Msg
}

func (s *CreateMultiModalTaskResponseBody) GetScore() *float32 {
	return s.Score
}

func (s *CreateMultiModalTaskResponseBody) GetTaskId() *string {
	return s.TaskId
}

func (s *CreateMultiModalTaskResponseBody) GetTaskName() *string {
	return s.TaskName
}

func (s *CreateMultiModalTaskResponseBody) SetMsg(v string) *CreateMultiModalTaskResponseBody {
	s.Msg = &v
	return s
}

func (s *CreateMultiModalTaskResponseBody) SetScore(v float32) *CreateMultiModalTaskResponseBody {
	s.Score = &v
	return s
}

func (s *CreateMultiModalTaskResponseBody) SetTaskId(v string) *CreateMultiModalTaskResponseBody {
	s.TaskId = &v
	return s
}

func (s *CreateMultiModalTaskResponseBody) SetTaskName(v string) *CreateMultiModalTaskResponseBody {
	s.TaskName = &v
	return s
}

func (s *CreateMultiModalTaskResponseBody) Validate() error {
	return dara.Validate(s)
}
