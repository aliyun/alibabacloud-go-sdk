// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateVideoTaskResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *CreateVideoTaskResponseBody
	GetCode() *string
	SetData(v *CreateVideoTaskResponseBodyData) *CreateVideoTaskResponseBody
	GetData() *CreateVideoTaskResponseBodyData
	SetMessage(v string) *CreateVideoTaskResponseBody
	GetMessage() *string
	SetRequestId(v string) *CreateVideoTaskResponseBody
	GetRequestId() *string
}

type CreateVideoTaskResponseBody struct {
	// The result code of the request processing. `OK` indicates that the call is successful, and the task progress is subject to data.taskStatus. If the call fails, the corresponding error code is returned.
	//
	// example:
	//
	// OK
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// The video generation task information, including the task ID, task type, current status, and submission time. The value is `null` if the call fails.
	Data *CreateVideoTaskResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	// The result description of the API call. The value is `SUCCESS` if the call is successful, or the cause of failure if the call fails.
	//
	// example:
	//
	// SUCCESS
	Message *string `json:"message,omitempty" xml:"message,omitempty"`
	// The request ID of the API call. Provide this value when troubleshooting call issues. To query the task progress, use data.taskId.
	//
	// example:
	//
	// demo-request-001
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s CreateVideoTaskResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CreateVideoTaskResponseBody) GoString() string {
	return s.String()
}

func (s *CreateVideoTaskResponseBody) GetCode() *string {
	return s.Code
}

func (s *CreateVideoTaskResponseBody) GetData() *CreateVideoTaskResponseBodyData {
	return s.Data
}

func (s *CreateVideoTaskResponseBody) GetMessage() *string {
	return s.Message
}

func (s *CreateVideoTaskResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CreateVideoTaskResponseBody) SetCode(v string) *CreateVideoTaskResponseBody {
	s.Code = &v
	return s
}

func (s *CreateVideoTaskResponseBody) SetData(v *CreateVideoTaskResponseBodyData) *CreateVideoTaskResponseBody {
	s.Data = v
	return s
}

func (s *CreateVideoTaskResponseBody) SetMessage(v string) *CreateVideoTaskResponseBody {
	s.Message = &v
	return s
}

func (s *CreateVideoTaskResponseBody) SetRequestId(v string) *CreateVideoTaskResponseBody {
	s.RequestId = &v
	return s
}

func (s *CreateVideoTaskResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateVideoTaskResponseBodyData struct {
	// The error code when the task execution fails, which is used to locate the cause of the task failure. The top-level code indicates the result of the API call. For the task status, see data.taskStatus.
	//
	// example:
	//
	// InvalidParameter
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// The task end time in ISO 8601 format with the time zone offset, such as `2026-11-20T20:01:00+08:00`. This parameter can be empty if the task has not ended.
	//
	// example:
	//
	// 2026-11-20T20:01:00+08:00
	EndTime *string `json:"endTime,omitempty" xml:"endTime,omitempty"`
	// The cause description when the task execution fails. You can use this parameter together with data.code for troubleshooting. The top-level message describes the result of the API call.
	//
	// example:
	//
	// Input material URL is unavailable or expired
	Message *string `json:"message,omitempty" xml:"message,omitempty"`
	// The task submission time in ISO 8601 format with the UTC+8 time zone offset, such as `2026-11-19T00:00:00+08:00`.
	//
	// example:
	//
	// 2026-11-19T00:00:00+08:00
	SubmitTime *string `json:"submitTime,omitempty" xml:"submitTime,omitempty"`
	// The task ID. When calling GetGenerationTask, pass this value as taskId to query the task progress and generation results.
	//
	// example:
	//
	// tsk_8a7247f39b2c4d80a6e51c70fd93b142
	TaskId *string `json:"taskId,omitempty" xml:"taskId,omitempty"`
	// The task status. Valid values: `PENDING` for waiting to be processed, `RUNNING` for processing, `SUCCEEDED` for success, `FAILED` for failure, and `CANCELED` for canceled.
	//
	// example:
	//
	// FAILED
	TaskStatus *string `json:"taskStatus,omitempty" xml:"taskStatus,omitempty"`
	// The task type. For video generation tasks created by this operation, the value is `VIDEO_GENERATION`.
	//
	// example:
	//
	// VIDEO_GENERATION
	TaskType *string `json:"taskType,omitempty" xml:"taskType,omitempty"`
}

func (s CreateVideoTaskResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s CreateVideoTaskResponseBodyData) GoString() string {
	return s.String()
}

func (s *CreateVideoTaskResponseBodyData) GetCode() *string {
	return s.Code
}

func (s *CreateVideoTaskResponseBodyData) GetEndTime() *string {
	return s.EndTime
}

func (s *CreateVideoTaskResponseBodyData) GetMessage() *string {
	return s.Message
}

func (s *CreateVideoTaskResponseBodyData) GetSubmitTime() *string {
	return s.SubmitTime
}

func (s *CreateVideoTaskResponseBodyData) GetTaskId() *string {
	return s.TaskId
}

func (s *CreateVideoTaskResponseBodyData) GetTaskStatus() *string {
	return s.TaskStatus
}

func (s *CreateVideoTaskResponseBodyData) GetTaskType() *string {
	return s.TaskType
}

func (s *CreateVideoTaskResponseBodyData) SetCode(v string) *CreateVideoTaskResponseBodyData {
	s.Code = &v
	return s
}

func (s *CreateVideoTaskResponseBodyData) SetEndTime(v string) *CreateVideoTaskResponseBodyData {
	s.EndTime = &v
	return s
}

func (s *CreateVideoTaskResponseBodyData) SetMessage(v string) *CreateVideoTaskResponseBodyData {
	s.Message = &v
	return s
}

func (s *CreateVideoTaskResponseBodyData) SetSubmitTime(v string) *CreateVideoTaskResponseBodyData {
	s.SubmitTime = &v
	return s
}

func (s *CreateVideoTaskResponseBodyData) SetTaskId(v string) *CreateVideoTaskResponseBodyData {
	s.TaskId = &v
	return s
}

func (s *CreateVideoTaskResponseBodyData) SetTaskStatus(v string) *CreateVideoTaskResponseBodyData {
	s.TaskStatus = &v
	return s
}

func (s *CreateVideoTaskResponseBodyData) SetTaskType(v string) *CreateVideoTaskResponseBodyData {
	s.TaskType = &v
	return s
}

func (s *CreateVideoTaskResponseBodyData) Validate() error {
	return dara.Validate(s)
}
