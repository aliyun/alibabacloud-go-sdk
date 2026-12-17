// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListVideoAutoFlipJobResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetJobs(v []*ListVideoAutoFlipJobResponseBodyJobs) *ListVideoAutoFlipJobResponseBody
	GetJobs() []*ListVideoAutoFlipJobResponseBodyJobs
	SetPageNumber(v int32) *ListVideoAutoFlipJobResponseBody
	GetPageNumber() *int32
	SetPageSize(v int32) *ListVideoAutoFlipJobResponseBody
	GetPageSize() *int32
	SetRequestId(v string) *ListVideoAutoFlipJobResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *ListVideoAutoFlipJobResponseBody
	GetSuccess() *bool
	SetTotal(v int64) *ListVideoAutoFlipJobResponseBody
	GetTotal() *int64
}

type ListVideoAutoFlipJobResponseBody struct {
	// The tasks on the current page, sorted in descending order of creation time. If no data is found, an empty array is returned.
	//
	// This parameter is required.
	Jobs []*ListVideoAutoFlipJobResponseBodyJobs `json:"Jobs,omitempty" xml:"Jobs,omitempty" type:"Repeated"`
	// The current page number. Pages start from 1.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The number of entries returned per page.
	//
	// This parameter is required.
	//
	// example:
	//
	// 20
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The ID of the request.
	//
	// This parameter is required.
	//
	// example:
	//
	// 4CE6F4F7-6C36-54FC-A8B1-F65268E3934E
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the request is successful. A value of true indicates success.
	//
	// This parameter is required.
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
	// The total number of tasks that match the query conditions.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1
	Total *int64 `json:"Total,omitempty" xml:"Total,omitempty"`
}

func (s ListVideoAutoFlipJobResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListVideoAutoFlipJobResponseBody) GoString() string {
	return s.String()
}

func (s *ListVideoAutoFlipJobResponseBody) GetJobs() []*ListVideoAutoFlipJobResponseBodyJobs {
	return s.Jobs
}

func (s *ListVideoAutoFlipJobResponseBody) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *ListVideoAutoFlipJobResponseBody) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListVideoAutoFlipJobResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListVideoAutoFlipJobResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *ListVideoAutoFlipJobResponseBody) GetTotal() *int64 {
	return s.Total
}

func (s *ListVideoAutoFlipJobResponseBody) SetJobs(v []*ListVideoAutoFlipJobResponseBodyJobs) *ListVideoAutoFlipJobResponseBody {
	s.Jobs = v
	return s
}

func (s *ListVideoAutoFlipJobResponseBody) SetPageNumber(v int32) *ListVideoAutoFlipJobResponseBody {
	s.PageNumber = &v
	return s
}

func (s *ListVideoAutoFlipJobResponseBody) SetPageSize(v int32) *ListVideoAutoFlipJobResponseBody {
	s.PageSize = &v
	return s
}

func (s *ListVideoAutoFlipJobResponseBody) SetRequestId(v string) *ListVideoAutoFlipJobResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListVideoAutoFlipJobResponseBody) SetSuccess(v bool) *ListVideoAutoFlipJobResponseBody {
	s.Success = &v
	return s
}

func (s *ListVideoAutoFlipJobResponseBody) SetTotal(v int64) *ListVideoAutoFlipJobResponseBody {
	s.Total = &v
	return s
}

func (s *ListVideoAutoFlipJobResponseBody) Validate() error {
	if s.Jobs != nil {
		for _, item := range s.Jobs {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListVideoAutoFlipJobResponseBodyJobs struct {
	// The current task step of the node.
	//
	// This parameter is required.
	//
	// example:
	//
	// MEDIA_REGISTER
	CurrentStep *string `json:"CurrentStep,omitempty" xml:"CurrentStep,omitempty"`
	// The error message that can be displayed to users. This parameter has a value only when the task status is FAILED. The language is determined by the YikeLang parameter in the current query.
	//
	// example:
	//
	// Resource not found
	DisplayErrorMessage *string `json:"DisplayErrorMessage,omitempty" xml:"DisplayErrorMessage,omitempty"`
	// The error code returned when the task fails.
	//
	// example:
	//
	// ResourceNotFound
	ErrorCode *string `json:"ErrorCode,omitempty" xml:"ErrorCode,omitempty"`
	// The common English description of the task failure. This parameter has a value only when the task status is FAILED.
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
	// The height of the output video, in pixels. This parameter is required and must be a positive integer. No default value is provided. The value is not limited to portrait mode or a 9:16 aspect ratio.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1920
	OutputHeight *int32 `json:"OutputHeight,omitempty" xml:"OutputHeight,omitempty"`
	// The width of the output video, in pixels. This parameter is required and must be a positive integer. No default value is provided.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1080
	OutputWidth *int32 `json:"OutputWidth,omitempty" xml:"OutputWidth,omitempty"`
	// The task result. This parameter has a value only when Status is FINISHED. Otherwise, the value is null.
	Result *ListVideoAutoFlipJobResponseBodyJobsResult `json:"Result,omitempty" xml:"Result,omitempty" type:"Struct"`
	// Indicates whether the task can be retried. This parameter is provided when the task fails. A value of true indicates that the task can be resubmitted. To re-execute the task, you must use a new ClientToken.
	Retryable *bool `json:"Retryable,omitempty" xml:"Retryable,omitempty"`
	// The business status of the task. A value of FINISHED indicates success, and a value of FAILED indicates failure. A successful query does not mean that the task is successful. Valid values: CREATED, EXECUTING, FINISHED, and FAILED.
	//
	// This parameter is required.
	//
	// example:
	//
	// FINISHED
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// The custom JSON string saved when the task is submitted. If this parameter is not specified, the value is null.
	//
	// example:
	//
	// {"campaign":"spring-demo"}
	UserData *string `json:"UserData,omitempty" xml:"UserData,omitempty"`
}

func (s ListVideoAutoFlipJobResponseBodyJobs) String() string {
	return dara.Prettify(s)
}

func (s ListVideoAutoFlipJobResponseBodyJobs) GoString() string {
	return s.String()
}

func (s *ListVideoAutoFlipJobResponseBodyJobs) GetCurrentStep() *string {
	return s.CurrentStep
}

func (s *ListVideoAutoFlipJobResponseBodyJobs) GetDisplayErrorMessage() *string {
	return s.DisplayErrorMessage
}

func (s *ListVideoAutoFlipJobResponseBodyJobs) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *ListVideoAutoFlipJobResponseBodyJobs) GetErrorMessage() *string {
	return s.ErrorMessage
}

func (s *ListVideoAutoFlipJobResponseBodyJobs) GetGmtCreateTime() *string {
	return s.GmtCreateTime
}

func (s *ListVideoAutoFlipJobResponseBodyJobs) GetGmtModifiedTime() *string {
	return s.GmtModifiedTime
}

func (s *ListVideoAutoFlipJobResponseBodyJobs) GetJobId() *string {
	return s.JobId
}

func (s *ListVideoAutoFlipJobResponseBodyJobs) GetMediaId() *string {
	return s.MediaId
}

func (s *ListVideoAutoFlipJobResponseBodyJobs) GetOutputHeight() *int32 {
	return s.OutputHeight
}

func (s *ListVideoAutoFlipJobResponseBodyJobs) GetOutputWidth() *int32 {
	return s.OutputWidth
}

func (s *ListVideoAutoFlipJobResponseBodyJobs) GetResult() *ListVideoAutoFlipJobResponseBodyJobsResult {
	return s.Result
}

func (s *ListVideoAutoFlipJobResponseBodyJobs) GetRetryable() *bool {
	return s.Retryable
}

func (s *ListVideoAutoFlipJobResponseBodyJobs) GetStatus() *string {
	return s.Status
}

func (s *ListVideoAutoFlipJobResponseBodyJobs) GetUserData() *string {
	return s.UserData
}

func (s *ListVideoAutoFlipJobResponseBodyJobs) SetCurrentStep(v string) *ListVideoAutoFlipJobResponseBodyJobs {
	s.CurrentStep = &v
	return s
}

func (s *ListVideoAutoFlipJobResponseBodyJobs) SetDisplayErrorMessage(v string) *ListVideoAutoFlipJobResponseBodyJobs {
	s.DisplayErrorMessage = &v
	return s
}

func (s *ListVideoAutoFlipJobResponseBodyJobs) SetErrorCode(v string) *ListVideoAutoFlipJobResponseBodyJobs {
	s.ErrorCode = &v
	return s
}

func (s *ListVideoAutoFlipJobResponseBodyJobs) SetErrorMessage(v string) *ListVideoAutoFlipJobResponseBodyJobs {
	s.ErrorMessage = &v
	return s
}

func (s *ListVideoAutoFlipJobResponseBodyJobs) SetGmtCreateTime(v string) *ListVideoAutoFlipJobResponseBodyJobs {
	s.GmtCreateTime = &v
	return s
}

func (s *ListVideoAutoFlipJobResponseBodyJobs) SetGmtModifiedTime(v string) *ListVideoAutoFlipJobResponseBodyJobs {
	s.GmtModifiedTime = &v
	return s
}

func (s *ListVideoAutoFlipJobResponseBodyJobs) SetJobId(v string) *ListVideoAutoFlipJobResponseBodyJobs {
	s.JobId = &v
	return s
}

func (s *ListVideoAutoFlipJobResponseBodyJobs) SetMediaId(v string) *ListVideoAutoFlipJobResponseBodyJobs {
	s.MediaId = &v
	return s
}

func (s *ListVideoAutoFlipJobResponseBodyJobs) SetOutputHeight(v int32) *ListVideoAutoFlipJobResponseBodyJobs {
	s.OutputHeight = &v
	return s
}

func (s *ListVideoAutoFlipJobResponseBodyJobs) SetOutputWidth(v int32) *ListVideoAutoFlipJobResponseBodyJobs {
	s.OutputWidth = &v
	return s
}

func (s *ListVideoAutoFlipJobResponseBodyJobs) SetResult(v *ListVideoAutoFlipJobResponseBodyJobsResult) *ListVideoAutoFlipJobResponseBodyJobs {
	s.Result = v
	return s
}

func (s *ListVideoAutoFlipJobResponseBodyJobs) SetRetryable(v bool) *ListVideoAutoFlipJobResponseBodyJobs {
	s.Retryable = &v
	return s
}

func (s *ListVideoAutoFlipJobResponseBodyJobs) SetStatus(v string) *ListVideoAutoFlipJobResponseBodyJobs {
	s.Status = &v
	return s
}

func (s *ListVideoAutoFlipJobResponseBodyJobs) SetUserData(v string) *ListVideoAutoFlipJobResponseBodyJobs {
	s.UserData = &v
	return s
}

func (s *ListVideoAutoFlipJobResponseBodyJobs) Validate() error {
	if s.Result != nil {
		if err := s.Result.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListVideoAutoFlipJobResponseBodyJobsResult struct {
	// The new media asset ID of the output video. This ID is saved as a persistent identifier for the output.
	//
	// This parameter is required.
	//
	// example:
	//
	// c0ceaa22b24b71f1bb0aa60d9a55df02
	MediaId *string `json:"MediaId,omitempty" xml:"MediaId,omitempty"`
	// The temporary playback or download URL of the output. If the media asset is temporarily unavailable, you can query it later by using MediaId.
	//
	// example:
	//
	// https://cdn.example.com/assets/2030/01/07/08/video/c0ceaa22b24b71f1bb0aa60d9a55df02.mp4
	MediaUrl *string `json:"MediaUrl,omitempty" xml:"MediaUrl,omitempty"`
}

func (s ListVideoAutoFlipJobResponseBodyJobsResult) String() string {
	return dara.Prettify(s)
}

func (s ListVideoAutoFlipJobResponseBodyJobsResult) GoString() string {
	return s.String()
}

func (s *ListVideoAutoFlipJobResponseBodyJobsResult) GetMediaId() *string {
	return s.MediaId
}

func (s *ListVideoAutoFlipJobResponseBodyJobsResult) GetMediaUrl() *string {
	return s.MediaUrl
}

func (s *ListVideoAutoFlipJobResponseBodyJobsResult) SetMediaId(v string) *ListVideoAutoFlipJobResponseBodyJobsResult {
	s.MediaId = &v
	return s
}

func (s *ListVideoAutoFlipJobResponseBodyJobsResult) SetMediaUrl(v string) *ListVideoAutoFlipJobResponseBodyJobsResult {
	s.MediaUrl = &v
	return s
}

func (s *ListVideoAutoFlipJobResponseBodyJobsResult) Validate() error {
	return dara.Validate(s)
}
