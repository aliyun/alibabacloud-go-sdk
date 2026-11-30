// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetGenerationTaskResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *GetGenerationTaskResponseBody
	GetCode() *string
	SetData(v *GetGenerationTaskResponseBodyData) *GetGenerationTaskResponseBody
	GetData() *GetGenerationTaskResponseBodyData
	SetMessage(v string) *GetGenerationTaskResponseBody
	GetMessage() *string
	SetRequestId(v string) *GetGenerationTaskResponseBody
	GetRequestId() *string
}

type GetGenerationTaskResponseBody struct {
	// The result code of the request. OK indicates that the call is successful. The task progress is subject to data.taskStatus. If the call fails, the corresponding error code is returned.
	//
	// example:
	//
	// OK
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// The current status and time information of the queried task. If the task is successful, this field also includes the list of generation results. If the call fails, the value is null.
	//
	// example:
	//
	// {"taskId":"tsk_8a7247f39b2c4d80a6e51c70fd93b142","taskType":"VIDEO_GENERATION","taskStatus":"SUCCEEDED","submitTime":"2026-11-20T20:00:00+08:00","endTime":"2026-11-20T20:01:00+08:00","results":[{"url":"https://example.com/videos/generated-video.mp4"}]}
	Data *GetGenerationTaskResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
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

func (s GetGenerationTaskResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetGenerationTaskResponseBody) GoString() string {
	return s.String()
}

func (s *GetGenerationTaskResponseBody) GetCode() *string {
	return s.Code
}

func (s *GetGenerationTaskResponseBody) GetData() *GetGenerationTaskResponseBodyData {
	return s.Data
}

func (s *GetGenerationTaskResponseBody) GetMessage() *string {
	return s.Message
}

func (s *GetGenerationTaskResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetGenerationTaskResponseBody) SetCode(v string) *GetGenerationTaskResponseBody {
	s.Code = &v
	return s
}

func (s *GetGenerationTaskResponseBody) SetData(v *GetGenerationTaskResponseBodyData) *GetGenerationTaskResponseBody {
	s.Data = v
	return s
}

func (s *GetGenerationTaskResponseBody) SetMessage(v string) *GetGenerationTaskResponseBody {
	s.Message = &v
	return s
}

func (s *GetGenerationTaskResponseBody) SetRequestId(v string) *GetGenerationTaskResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetGenerationTaskResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetGenerationTaskResponseBodyData struct {
	// The error code returned when the task execution fails. This code is used to locate the cause of the task failure. The top-level code indicates the result of the API call. For the task status, see data.taskStatus.
	//
	// example:
	//
	// InvalidParameter
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// The time when the task ended. The time is in ISO 8601 format with the UTC+8 offset. This field is omitted if the task has not ended.
	//
	// example:
	//
	// 2026-11-19T00:00:00+08:00
	EndTime *string `json:"endTime,omitempty" xml:"endTime,omitempty"`
	// The cause description returned when the task execution fails. You can use this description together with data.code for troubleshooting. The top-level message describes the result of the API call.
	//
	// example:
	//
	// Input material URL is unavailable or expired
	Message *string `json:"message,omitempty" xml:"message,omitempty"`
	// The list of generation results. This field is returned only when taskStatus is SUCCEEDED. Each item contains the URL of a generated video.
	Results []*GetGenerationTaskResponseBodyDataResults `json:"results,omitempty" xml:"results,omitempty" type:"Repeated"`
	// The time when the task was submitted. The time is in ISO 8601 format with the UTC+8 offset, such as 2026-11-19T00:00:00+08:00.
	//
	// example:
	//
	// 2026-11-19T00:00:00+08:00
	SubmitTime *string `json:"submitTime,omitempty" xml:"submitTime,omitempty"`
	// The ID of the task corresponding to this query. This value matches the data.taskId returned by the create operation.
	//
	// example:
	//
	// tsk_8a7247f39b2c4d80a6e51c70fd93b142
	TaskId *string `json:"taskId,omitempty" xml:"taskId,omitempty"`
	// The task status. Valid values:
	//
	// - PENDING: Waiting to be processed.
	//
	// - RUNNING: Processing.
	//
	// - SUCCEEDED: Successful.
	//
	// - FAILED: Failed.
	//
	// - CANCELED: Canceled.
	//
	// example:
	//
	// SUCCEEDED
	TaskStatus *string `json:"taskStatus,omitempty" xml:"taskStatus,omitempty"`
	// The task type. Valid values:
	//
	// - VIDEO_GENERATION: Video generation.
	//
	// - VIRAL_REPLICA: Viral video replica.
	//
	// example:
	//
	// VIDEO_GENERATION
	TaskType *string `json:"taskType,omitempty" xml:"taskType,omitempty"`
}

func (s GetGenerationTaskResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s GetGenerationTaskResponseBodyData) GoString() string {
	return s.String()
}

func (s *GetGenerationTaskResponseBodyData) GetCode() *string {
	return s.Code
}

func (s *GetGenerationTaskResponseBodyData) GetEndTime() *string {
	return s.EndTime
}

func (s *GetGenerationTaskResponseBodyData) GetMessage() *string {
	return s.Message
}

func (s *GetGenerationTaskResponseBodyData) GetResults() []*GetGenerationTaskResponseBodyDataResults {
	return s.Results
}

func (s *GetGenerationTaskResponseBodyData) GetSubmitTime() *string {
	return s.SubmitTime
}

func (s *GetGenerationTaskResponseBodyData) GetTaskId() *string {
	return s.TaskId
}

func (s *GetGenerationTaskResponseBodyData) GetTaskStatus() *string {
	return s.TaskStatus
}

func (s *GetGenerationTaskResponseBodyData) GetTaskType() *string {
	return s.TaskType
}

func (s *GetGenerationTaskResponseBodyData) SetCode(v string) *GetGenerationTaskResponseBodyData {
	s.Code = &v
	return s
}

func (s *GetGenerationTaskResponseBodyData) SetEndTime(v string) *GetGenerationTaskResponseBodyData {
	s.EndTime = &v
	return s
}

func (s *GetGenerationTaskResponseBodyData) SetMessage(v string) *GetGenerationTaskResponseBodyData {
	s.Message = &v
	return s
}

func (s *GetGenerationTaskResponseBodyData) SetResults(v []*GetGenerationTaskResponseBodyDataResults) *GetGenerationTaskResponseBodyData {
	s.Results = v
	return s
}

func (s *GetGenerationTaskResponseBodyData) SetSubmitTime(v string) *GetGenerationTaskResponseBodyData {
	s.SubmitTime = &v
	return s
}

func (s *GetGenerationTaskResponseBodyData) SetTaskId(v string) *GetGenerationTaskResponseBodyData {
	s.TaskId = &v
	return s
}

func (s *GetGenerationTaskResponseBodyData) SetTaskStatus(v string) *GetGenerationTaskResponseBodyData {
	s.TaskStatus = &v
	return s
}

func (s *GetGenerationTaskResponseBodyData) SetTaskType(v string) *GetGenerationTaskResponseBodyData {
	s.TaskType = &v
	return s
}

func (s *GetGenerationTaskResponseBodyData) Validate() error {
	if s.Results != nil {
		for _, item := range s.Results {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type GetGenerationTaskResponseBodyDataResults struct {
	// The access URL of the generated video in this item. You can use this URL to obtain the video file generated by the task.
	//
	// example:
	//
	// https://example.com/videos/generated-video.mp4
	Url *string `json:"url,omitempty" xml:"url,omitempty"`
}

func (s GetGenerationTaskResponseBodyDataResults) String() string {
	return dara.Prettify(s)
}

func (s GetGenerationTaskResponseBodyDataResults) GoString() string {
	return s.String()
}

func (s *GetGenerationTaskResponseBodyDataResults) GetUrl() *string {
	return s.Url
}

func (s *GetGenerationTaskResponseBodyDataResults) SetUrl(v string) *GetGenerationTaskResponseBodyDataResults {
	s.Url = &v
	return s
}

func (s *GetGenerationTaskResponseBodyDataResults) Validate() error {
	return dara.Validate(s)
}
