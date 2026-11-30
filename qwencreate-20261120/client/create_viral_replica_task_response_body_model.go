// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateViralReplicaTaskResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *CreateViralReplicaTaskResponseBody
	GetCode() *string
	SetData(v *CreateViralReplicaTaskResponseBodyData) *CreateViralReplicaTaskResponseBody
	GetData() *CreateViralReplicaTaskResponseBodyData
	SetMessage(v string) *CreateViralReplicaTaskResponseBody
	GetMessage() *string
	SetRequestId(v string) *CreateViralReplicaTaskResponseBody
	GetRequestId() *string
}

type CreateViralReplicaTaskResponseBody struct {
	// The result code of the request processing. OK indicates that the call is successful, and the task progress is subject to data.taskStatus. If the call fails, the corresponding error code is returned.
	//
	// example:
	//
	// OK
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// The information about the viral video replication task created in this call, including the task ID and current status. If the task has failed, this object may also contain the task error details. The value is null if the call fails.
	Data *CreateViralReplicaTaskResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	// The result description of the API call. The value is SUCCESS if the call is successful, or the cause of the failure if the call fails.
	//
	// example:
	//
	// SUCCESS
	Message *string `json:"message,omitempty" xml:"message,omitempty"`
	// The request ID of the API call. Provide this value when you troubleshoot call issues. To query the task progress, use data.taskId.
	//
	// example:
	//
	// demo-request-001
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s CreateViralReplicaTaskResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CreateViralReplicaTaskResponseBody) GoString() string {
	return s.String()
}

func (s *CreateViralReplicaTaskResponseBody) GetCode() *string {
	return s.Code
}

func (s *CreateViralReplicaTaskResponseBody) GetData() *CreateViralReplicaTaskResponseBodyData {
	return s.Data
}

func (s *CreateViralReplicaTaskResponseBody) GetMessage() *string {
	return s.Message
}

func (s *CreateViralReplicaTaskResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CreateViralReplicaTaskResponseBody) SetCode(v string) *CreateViralReplicaTaskResponseBody {
	s.Code = &v
	return s
}

func (s *CreateViralReplicaTaskResponseBody) SetData(v *CreateViralReplicaTaskResponseBodyData) *CreateViralReplicaTaskResponseBody {
	s.Data = v
	return s
}

func (s *CreateViralReplicaTaskResponseBody) SetMessage(v string) *CreateViralReplicaTaskResponseBody {
	s.Message = &v
	return s
}

func (s *CreateViralReplicaTaskResponseBody) SetRequestId(v string) *CreateViralReplicaTaskResponseBody {
	s.RequestId = &v
	return s
}

func (s *CreateViralReplicaTaskResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateViralReplicaTaskResponseBodyData struct {
	// The task-level error code. This parameter is returned when an error occurs during task processing and an error code is available. You can use this parameter together with message in the same object for troubleshooting.
	//
	// example:
	//
	// InvalidParameter
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// The task end time in ISO 8601 format with the UTC+8 time zone offset. This parameter is omitted if the task has not ended.
	//
	// example:
	//
	// 2026-11-20T20:01:00+08:00
	EndTime *string `json:"endTime,omitempty" xml:"endTime,omitempty"`
	// The task-level error description. This parameter is returned when error details are available to explain the cause of the replication task failure.
	//
	// example:
	//
	// Input material URL is unavailable or expired
	Message *string `json:"message,omitempty" xml:"message,omitempty"`
	// The task submission time in ISO 8601 format with the UTC+8 time zone offset, such as 2026-11-19T00:00:00+08:00.
	//
	// example:
	//
	// 2026-11-20T20:00:00+08:00
	SubmitTime *string `json:"submitTime,omitempty" xml:"submitTime,omitempty"`
	// The task ID. When you call GetGenerationTask, pass this value as taskId to query the task progress and generation results.
	//
	// example:
	//
	// task_example_001
	TaskId *string `json:"taskId,omitempty" xml:"taskId,omitempty"`
	// The task status. PENDING indicates that the task is waiting to be processed. RUNNING indicates that the task is being processed. SUCCEEDED indicates that the task is successful. FAILED indicates that the task failed. CANCELED indicates that the task is canceled.
	//
	// example:
	//
	// FAILED
	TaskStatus *string `json:"taskStatus,omitempty" xml:"taskStatus,omitempty"`
	// The task type. For a viral video replication task created by this operation, the value is VIRAL_REPLICA.
	//
	// example:
	//
	// VIRAL_REPLICA
	TaskType *string `json:"taskType,omitempty" xml:"taskType,omitempty"`
}

func (s CreateViralReplicaTaskResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s CreateViralReplicaTaskResponseBodyData) GoString() string {
	return s.String()
}

func (s *CreateViralReplicaTaskResponseBodyData) GetCode() *string {
	return s.Code
}

func (s *CreateViralReplicaTaskResponseBodyData) GetEndTime() *string {
	return s.EndTime
}

func (s *CreateViralReplicaTaskResponseBodyData) GetMessage() *string {
	return s.Message
}

func (s *CreateViralReplicaTaskResponseBodyData) GetSubmitTime() *string {
	return s.SubmitTime
}

func (s *CreateViralReplicaTaskResponseBodyData) GetTaskId() *string {
	return s.TaskId
}

func (s *CreateViralReplicaTaskResponseBodyData) GetTaskStatus() *string {
	return s.TaskStatus
}

func (s *CreateViralReplicaTaskResponseBodyData) GetTaskType() *string {
	return s.TaskType
}

func (s *CreateViralReplicaTaskResponseBodyData) SetCode(v string) *CreateViralReplicaTaskResponseBodyData {
	s.Code = &v
	return s
}

func (s *CreateViralReplicaTaskResponseBodyData) SetEndTime(v string) *CreateViralReplicaTaskResponseBodyData {
	s.EndTime = &v
	return s
}

func (s *CreateViralReplicaTaskResponseBodyData) SetMessage(v string) *CreateViralReplicaTaskResponseBodyData {
	s.Message = &v
	return s
}

func (s *CreateViralReplicaTaskResponseBodyData) SetSubmitTime(v string) *CreateViralReplicaTaskResponseBodyData {
	s.SubmitTime = &v
	return s
}

func (s *CreateViralReplicaTaskResponseBodyData) SetTaskId(v string) *CreateViralReplicaTaskResponseBodyData {
	s.TaskId = &v
	return s
}

func (s *CreateViralReplicaTaskResponseBodyData) SetTaskStatus(v string) *CreateViralReplicaTaskResponseBodyData {
	s.TaskStatus = &v
	return s
}

func (s *CreateViralReplicaTaskResponseBodyData) SetTaskType(v string) *CreateViralReplicaTaskResponseBodyData {
	s.TaskType = &v
	return s
}

func (s *CreateViralReplicaTaskResponseBodyData) Validate() error {
	return dara.Validate(s)
}
