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
	// The result code of the request. A value of OK indicates that the call is successful, and the task progress is subject to data.taskStatus. If the call fails, the corresponding error code is returned.
	//
	// example:
	//
	// OK
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// The current status and time information of the queried task. If the task is successful, this field also contains the list of generation results. If the call fails, the value is null.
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
	// The error code returned when the task execution fails. This code is used to locate the cause of the task failure. The top-level code field indicates the result of the API call. For the task status, see data.taskStatus.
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
	// The cause description returned when the task execution fails. You can use this description together with data.code for troubleshooting. The top-level message field describes the result of the API call.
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
	// The ID of the task corresponding to this query. This value corresponds to the data.taskId returned by the create operation.
	//
	// example:
	//
	// tsk_8a7247f39b2c4d80a6e51c70fd93b142
	TaskId *string `json:"taskId,omitempty" xml:"taskId,omitempty"`
	// The status of the task. Valid values: PENDING: The task is waiting to be processed. RUNNING: The task is being processed. SUCCEEDED: The task is successful. FAILED: The task failed. CANCELED: The task is canceled.
	//
	// example:
	//
	// SUCCEEDED
	TaskStatus *string `json:"taskStatus,omitempty" xml:"taskStatus,omitempty"`
	// The type of the task. A value of VIDEO_GENERATION indicates video generation, and a value of VIRAL_REPLICA indicates viral video replication.
	//
	// example:
	//
	// VIDEO_GENERATION
	TaskType *string `json:"taskType,omitempty" xml:"taskType,omitempty"`
	// The usage information returned after a video is generated or a viral video is successfully replicated. Durations are rounded to two decimal places, and fields that cannot be retrieved are omitted.
	Usage *GetGenerationTaskResponseBodyDataUsage `json:"usage,omitempty" xml:"usage,omitempty" type:"Struct"`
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

func (s *GetGenerationTaskResponseBodyData) GetUsage() *GetGenerationTaskResponseBodyDataUsage {
	return s.Usage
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

func (s *GetGenerationTaskResponseBodyData) SetUsage(v *GetGenerationTaskResponseBodyDataUsage) *GetGenerationTaskResponseBodyData {
	s.Usage = v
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
	if s.Usage != nil {
		if err := s.Usage.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetGenerationTaskResponseBodyDataResults struct {
	// The URL of the last frame image of the generated video. This field is returned when returnLastFrame is set to true and the last frame is successfully generated.
	//
	// example:
	//
	// https://example.com/last-frame.jpg
	LastFrameUrl *string `json:"lastFrameUrl,omitempty" xml:"lastFrameUrl,omitempty"`
	// The file format of the generated video. Valid values: mp4 and mov.
	//
	// example:
	//
	// mp4
	OutputFormat *string `json:"outputFormat,omitempty" xml:"outputFormat,omitempty"`
	// The URL of the generated video. You can use this URL to obtain the video file generated by the task.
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

func (s *GetGenerationTaskResponseBodyDataResults) GetLastFrameUrl() *string {
	return s.LastFrameUrl
}

func (s *GetGenerationTaskResponseBodyDataResults) GetOutputFormat() *string {
	return s.OutputFormat
}

func (s *GetGenerationTaskResponseBodyDataResults) GetUrl() *string {
	return s.Url
}

func (s *GetGenerationTaskResponseBodyDataResults) SetLastFrameUrl(v string) *GetGenerationTaskResponseBodyDataResults {
	s.LastFrameUrl = &v
	return s
}

func (s *GetGenerationTaskResponseBodyDataResults) SetOutputFormat(v string) *GetGenerationTaskResponseBodyDataResults {
	s.OutputFormat = &v
	return s
}

func (s *GetGenerationTaskResponseBodyDataResults) SetUrl(v string) *GetGenerationTaskResponseBodyDataResults {
	s.Url = &v
	return s
}

func (s *GetGenerationTaskResponseBodyDataResults) Validate() error {
	return dara.Validate(s)
}

type GetGenerationTaskResponseBodyDataUsage struct {
	// The sum of the input video duration and the output video duration, in seconds.
	//
	// example:
	//
	// 10.75
	Duration *float64 `json:"duration,omitempty" xml:"duration,omitempty"`
	// The total duration of the input videos, in seconds. For viral video replication, only the main video is counted.
	//
	// example:
	//
	// 5.23
	InputVideoDuration *float64 `json:"inputVideoDuration,omitempty" xml:"inputVideoDuration,omitempty"`
	// The total duration of the actually generated videos, in seconds.
	//
	// example:
	//
	// 5.52
	OutputVideoDuration *float64 `json:"outputVideoDuration,omitempty" xml:"outputVideoDuration,omitempty"`
	// The aspect ratio of the output video.
	//
	// example:
	//
	// 16:9
	Ratio *string `json:"ratio,omitempty" xml:"ratio,omitempty"`
	// The output resolution tier. For example, 720 indicates 720p.
	//
	// example:
	//
	// 720
	Sr *int32 `json:"sr,omitempty" xml:"sr,omitempty"`
	// The number of generated videos.
	//
	// example:
	//
	// 1
	VideoCount *int32 `json:"videoCount,omitempty" xml:"videoCount,omitempty"`
}

func (s GetGenerationTaskResponseBodyDataUsage) String() string {
	return dara.Prettify(s)
}

func (s GetGenerationTaskResponseBodyDataUsage) GoString() string {
	return s.String()
}

func (s *GetGenerationTaskResponseBodyDataUsage) GetDuration() *float64 {
	return s.Duration
}

func (s *GetGenerationTaskResponseBodyDataUsage) GetInputVideoDuration() *float64 {
	return s.InputVideoDuration
}

func (s *GetGenerationTaskResponseBodyDataUsage) GetOutputVideoDuration() *float64 {
	return s.OutputVideoDuration
}

func (s *GetGenerationTaskResponseBodyDataUsage) GetRatio() *string {
	return s.Ratio
}

func (s *GetGenerationTaskResponseBodyDataUsage) GetSr() *int32 {
	return s.Sr
}

func (s *GetGenerationTaskResponseBodyDataUsage) GetVideoCount() *int32 {
	return s.VideoCount
}

func (s *GetGenerationTaskResponseBodyDataUsage) SetDuration(v float64) *GetGenerationTaskResponseBodyDataUsage {
	s.Duration = &v
	return s
}

func (s *GetGenerationTaskResponseBodyDataUsage) SetInputVideoDuration(v float64) *GetGenerationTaskResponseBodyDataUsage {
	s.InputVideoDuration = &v
	return s
}

func (s *GetGenerationTaskResponseBodyDataUsage) SetOutputVideoDuration(v float64) *GetGenerationTaskResponseBodyDataUsage {
	s.OutputVideoDuration = &v
	return s
}

func (s *GetGenerationTaskResponseBodyDataUsage) SetRatio(v string) *GetGenerationTaskResponseBodyDataUsage {
	s.Ratio = &v
	return s
}

func (s *GetGenerationTaskResponseBodyDataUsage) SetSr(v int32) *GetGenerationTaskResponseBodyDataUsage {
	s.Sr = &v
	return s
}

func (s *GetGenerationTaskResponseBodyDataUsage) SetVideoCount(v int32) *GetGenerationTaskResponseBodyDataUsage {
	s.VideoCount = &v
	return s
}

func (s *GetGenerationTaskResponseBodyDataUsage) Validate() error {
	return dara.Validate(s)
}
