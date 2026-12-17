// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetVideoAutoFlipJobResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetJob(v *GetVideoAutoFlipJobResponseBodyJob) *GetVideoAutoFlipJobResponseBody
	GetJob() *GetVideoAutoFlipJobResponseBodyJob
	SetRequestId(v string) *GetVideoAutoFlipJobResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *GetVideoAutoFlipJobResponseBody
	GetSuccess() *bool
}

type GetVideoAutoFlipJobResponseBody struct {
	// The task details.
	//
	// This parameter is required.
	Job *GetVideoAutoFlipJobResponseBodyJob `json:"Job,omitempty" xml:"Job,omitempty" type:"Struct"`
	// The ID of the request.
	//
	// This parameter is required.
	//
	// example:
	//
	// D08F270C-FFBA-583B-A5C9-2364043CE20C
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the request is successful. A value of true indicates that the request is successful.
	//
	// This parameter is required.
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s GetVideoAutoFlipJobResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetVideoAutoFlipJobResponseBody) GoString() string {
	return s.String()
}

func (s *GetVideoAutoFlipJobResponseBody) GetJob() *GetVideoAutoFlipJobResponseBodyJob {
	return s.Job
}

func (s *GetVideoAutoFlipJobResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetVideoAutoFlipJobResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *GetVideoAutoFlipJobResponseBody) SetJob(v *GetVideoAutoFlipJobResponseBodyJob) *GetVideoAutoFlipJobResponseBody {
	s.Job = v
	return s
}

func (s *GetVideoAutoFlipJobResponseBody) SetRequestId(v string) *GetVideoAutoFlipJobResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetVideoAutoFlipJobResponseBody) SetSuccess(v bool) *GetVideoAutoFlipJobResponseBody {
	s.Success = &v
	return s
}

func (s *GetVideoAutoFlipJobResponseBody) Validate() error {
	if s.Job != nil {
		if err := s.Job.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetVideoAutoFlipJobResponseBodyJob struct {
	// The current task step of the node.
	//
	// This parameter is required.
	//
	// example:
	//
	// MEDIA_REGISTER
	CurrentStep *string `json:"CurrentStep,omitempty" xml:"CurrentStep,omitempty"`
	// The error message that can be displayed to users. This parameter has a value only when the status is FAILED. The language is determined by the YikeLang parameter in the current query.
	//
	// example:
	//
	// The specified resource is not found
	DisplayErrorMessage *string `json:"DisplayErrorMessage,omitempty" xml:"DisplayErrorMessage,omitempty"`
	// The error code returned when the task fails.
	//
	// example:
	//
	// ResourceNotFound
	ErrorCode *string `json:"ErrorCode,omitempty" xml:"ErrorCode,omitempty"`
	// The common English description of the task failure. This parameter has a value only when the status is FAILED.
	//
	// example:
	//
	// The requested resource was not found
	ErrorMessage *string `json:"ErrorMessage,omitempty" xml:"ErrorMessage,omitempty"`
	// The creation time in ISO 8601 format.
	//
	// This parameter is required.
	//
	// Use the UTC time format: yyyy-MM-ddTHH:mmZ
	//
	// example:
	//
	// 2030-01-07T08:00:00Z
	GmtCreateTime *string `json:"GmtCreateTime,omitempty" xml:"GmtCreateTime,omitempty"`
	// The last update time in ISO 8601 format.
	//
	// This parameter is required.
	//
	// Use the UTC time format: yyyy-MM-ddTHH:mmZ
	//
	// example:
	//
	// 2030-01-07T08:00:05Z
	GmtModifiedTime *string `json:"GmtModifiedTime,omitempty" xml:"GmtModifiedTime,omitempty"`
	// The business ID of the task, which is returned by the submit operation.
	//
	// This parameter is required.
	//
	// example:
	//
	// vaf_1e513a549c2e45d1abfd1c1493f524a0
	JobId *string `json:"JobId,omitempty" xml:"JobId,omitempty"`
	// The media asset ID of the source video when the task is submitted.
	//
	// This parameter is required.
	//
	// example:
	//
	// 29fe30a0efa971f1ae2a7937aca6df02
	MediaId *string `json:"MediaId,omitempty" xml:"MediaId,omitempty"`
	// The height of the output video in pixels. This parameter is required and must be a positive integer. No default value is provided. The height is not limited to portrait mode or a 9:16 aspect ratio.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1920
	OutputHeight *int32 `json:"OutputHeight,omitempty" xml:"OutputHeight,omitempty"`
	// The width of the output video in pixels. This parameter is required and must be a positive integer. No default value is provided.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1080
	OutputWidth *int32 `json:"OutputWidth,omitempty" xml:"OutputWidth,omitempty"`
	// The task result. This parameter has a value only when Status is FINISHED. Otherwise, the value is null.
	Result *GetVideoAutoFlipJobResponseBodyJobResult `json:"Result,omitempty" xml:"Result,omitempty" type:"Struct"`
	// Indicates whether the task can be retried. This parameter is provided when the task fails. A value of true indicates that the task can be resubmitted. To re-execute the task, you must use a new ClientToken.
	Retryable *bool `json:"Retryable,omitempty" xml:"Retryable,omitempty"`
	// The business status of the task. A value of FINISHED indicates that the task is successful, and a value of FAILED indicates that the task has failed. A successful query response does not indicate that the task is successful. Valid values: CREATED, EXECUTING, FINISHED, and FAILED.
	//
	// This parameter is required.
	//
	// example:
	//
	// FINISHED
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// The custom JSON string saved during submission. If this parameter is not passed, the value is null.
	//
	// example:
	//
	// {"campaign":"spring-demo"}
	UserData *string `json:"UserData,omitempty" xml:"UserData,omitempty"`
}

func (s GetVideoAutoFlipJobResponseBodyJob) String() string {
	return dara.Prettify(s)
}

func (s GetVideoAutoFlipJobResponseBodyJob) GoString() string {
	return s.String()
}

func (s *GetVideoAutoFlipJobResponseBodyJob) GetCurrentStep() *string {
	return s.CurrentStep
}

func (s *GetVideoAutoFlipJobResponseBodyJob) GetDisplayErrorMessage() *string {
	return s.DisplayErrorMessage
}

func (s *GetVideoAutoFlipJobResponseBodyJob) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *GetVideoAutoFlipJobResponseBodyJob) GetErrorMessage() *string {
	return s.ErrorMessage
}

func (s *GetVideoAutoFlipJobResponseBodyJob) GetGmtCreateTime() *string {
	return s.GmtCreateTime
}

func (s *GetVideoAutoFlipJobResponseBodyJob) GetGmtModifiedTime() *string {
	return s.GmtModifiedTime
}

func (s *GetVideoAutoFlipJobResponseBodyJob) GetJobId() *string {
	return s.JobId
}

func (s *GetVideoAutoFlipJobResponseBodyJob) GetMediaId() *string {
	return s.MediaId
}

func (s *GetVideoAutoFlipJobResponseBodyJob) GetOutputHeight() *int32 {
	return s.OutputHeight
}

func (s *GetVideoAutoFlipJobResponseBodyJob) GetOutputWidth() *int32 {
	return s.OutputWidth
}

func (s *GetVideoAutoFlipJobResponseBodyJob) GetResult() *GetVideoAutoFlipJobResponseBodyJobResult {
	return s.Result
}

func (s *GetVideoAutoFlipJobResponseBodyJob) GetRetryable() *bool {
	return s.Retryable
}

func (s *GetVideoAutoFlipJobResponseBodyJob) GetStatus() *string {
	return s.Status
}

func (s *GetVideoAutoFlipJobResponseBodyJob) GetUserData() *string {
	return s.UserData
}

func (s *GetVideoAutoFlipJobResponseBodyJob) SetCurrentStep(v string) *GetVideoAutoFlipJobResponseBodyJob {
	s.CurrentStep = &v
	return s
}

func (s *GetVideoAutoFlipJobResponseBodyJob) SetDisplayErrorMessage(v string) *GetVideoAutoFlipJobResponseBodyJob {
	s.DisplayErrorMessage = &v
	return s
}

func (s *GetVideoAutoFlipJobResponseBodyJob) SetErrorCode(v string) *GetVideoAutoFlipJobResponseBodyJob {
	s.ErrorCode = &v
	return s
}

func (s *GetVideoAutoFlipJobResponseBodyJob) SetErrorMessage(v string) *GetVideoAutoFlipJobResponseBodyJob {
	s.ErrorMessage = &v
	return s
}

func (s *GetVideoAutoFlipJobResponseBodyJob) SetGmtCreateTime(v string) *GetVideoAutoFlipJobResponseBodyJob {
	s.GmtCreateTime = &v
	return s
}

func (s *GetVideoAutoFlipJobResponseBodyJob) SetGmtModifiedTime(v string) *GetVideoAutoFlipJobResponseBodyJob {
	s.GmtModifiedTime = &v
	return s
}

func (s *GetVideoAutoFlipJobResponseBodyJob) SetJobId(v string) *GetVideoAutoFlipJobResponseBodyJob {
	s.JobId = &v
	return s
}

func (s *GetVideoAutoFlipJobResponseBodyJob) SetMediaId(v string) *GetVideoAutoFlipJobResponseBodyJob {
	s.MediaId = &v
	return s
}

func (s *GetVideoAutoFlipJobResponseBodyJob) SetOutputHeight(v int32) *GetVideoAutoFlipJobResponseBodyJob {
	s.OutputHeight = &v
	return s
}

func (s *GetVideoAutoFlipJobResponseBodyJob) SetOutputWidth(v int32) *GetVideoAutoFlipJobResponseBodyJob {
	s.OutputWidth = &v
	return s
}

func (s *GetVideoAutoFlipJobResponseBodyJob) SetResult(v *GetVideoAutoFlipJobResponseBodyJobResult) *GetVideoAutoFlipJobResponseBodyJob {
	s.Result = v
	return s
}

func (s *GetVideoAutoFlipJobResponseBodyJob) SetRetryable(v bool) *GetVideoAutoFlipJobResponseBodyJob {
	s.Retryable = &v
	return s
}

func (s *GetVideoAutoFlipJobResponseBodyJob) SetStatus(v string) *GetVideoAutoFlipJobResponseBodyJob {
	s.Status = &v
	return s
}

func (s *GetVideoAutoFlipJobResponseBodyJob) SetUserData(v string) *GetVideoAutoFlipJobResponseBodyJob {
	s.UserData = &v
	return s
}

func (s *GetVideoAutoFlipJobResponseBodyJob) Validate() error {
	if s.Result != nil {
		if err := s.Result.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetVideoAutoFlipJobResponseBodyJobResult struct {
	// The new media asset ID of the output video. This ID is saved as a persistent identifier for the output.
	//
	// This parameter is required.
	//
	// example:
	//
	// c0ceaa22b24b71f1bb0aa60d9a55df02
	MediaId *string `json:"MediaId,omitempty" xml:"MediaId,omitempty"`
	// The temporary playback or download URL of the output. If the media asset is temporarily unavailable, you can query it again later by using MediaId.
	//
	// example:
	//
	// https://cdn.example.com/assets/2030/01/07/08/video/c0ceaa22b24b71f1bb0aa60d9a55df02.mp4
	MediaUrl *string `json:"MediaUrl,omitempty" xml:"MediaUrl,omitempty"`
}

func (s GetVideoAutoFlipJobResponseBodyJobResult) String() string {
	return dara.Prettify(s)
}

func (s GetVideoAutoFlipJobResponseBodyJobResult) GoString() string {
	return s.String()
}

func (s *GetVideoAutoFlipJobResponseBodyJobResult) GetMediaId() *string {
	return s.MediaId
}

func (s *GetVideoAutoFlipJobResponseBodyJobResult) GetMediaUrl() *string {
	return s.MediaUrl
}

func (s *GetVideoAutoFlipJobResponseBodyJobResult) SetMediaId(v string) *GetVideoAutoFlipJobResponseBodyJobResult {
	s.MediaId = &v
	return s
}

func (s *GetVideoAutoFlipJobResponseBodyJobResult) SetMediaUrl(v string) *GetVideoAutoFlipJobResponseBodyJobResult {
	s.MediaUrl = &v
	return s
}

func (s *GetVideoAutoFlipJobResponseBodyJobResult) Validate() error {
	return dara.Validate(s)
}
