// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListVideoSuperResolutionJobResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetJobs(v []*ListVideoSuperResolutionJobResponseBodyJobs) *ListVideoSuperResolutionJobResponseBody
	GetJobs() []*ListVideoSuperResolutionJobResponseBodyJobs
	SetPageNumber(v int32) *ListVideoSuperResolutionJobResponseBody
	GetPageNumber() *int32
	SetPageSize(v int32) *ListVideoSuperResolutionJobResponseBody
	GetPageSize() *int32
	SetRequestId(v string) *ListVideoSuperResolutionJobResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *ListVideoSuperResolutionJobResponseBody
	GetSuccess() *bool
	SetTotal(v int64) *ListVideoSuperResolutionJobResponseBody
	GetTotal() *int64
}

type ListVideoSuperResolutionJobResponseBody struct {
	// The jobs on the current page, sorted in descending order of creation time. An empty array is returned if no data is found.
	//
	// This parameter is required.
	Jobs []*ListVideoSuperResolutionJobResponseBodyJobs `json:"Jobs,omitempty" xml:"Jobs,omitempty" type:"Repeated"`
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
	// F61FA06A-556E-5A16-9D7E-1407099F9B1F
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the request is successful. The value is true if the request is successful.
	//
	// This parameter is required.
	//
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
	// The total number of jobs that match the specified conditions.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1
	Total *int64 `json:"Total,omitempty" xml:"Total,omitempty"`
}

func (s ListVideoSuperResolutionJobResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListVideoSuperResolutionJobResponseBody) GoString() string {
	return s.String()
}

func (s *ListVideoSuperResolutionJobResponseBody) GetJobs() []*ListVideoSuperResolutionJobResponseBodyJobs {
	return s.Jobs
}

func (s *ListVideoSuperResolutionJobResponseBody) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *ListVideoSuperResolutionJobResponseBody) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListVideoSuperResolutionJobResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListVideoSuperResolutionJobResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *ListVideoSuperResolutionJobResponseBody) GetTotal() *int64 {
	return s.Total
}

func (s *ListVideoSuperResolutionJobResponseBody) SetJobs(v []*ListVideoSuperResolutionJobResponseBodyJobs) *ListVideoSuperResolutionJobResponseBody {
	s.Jobs = v
	return s
}

func (s *ListVideoSuperResolutionJobResponseBody) SetPageNumber(v int32) *ListVideoSuperResolutionJobResponseBody {
	s.PageNumber = &v
	return s
}

func (s *ListVideoSuperResolutionJobResponseBody) SetPageSize(v int32) *ListVideoSuperResolutionJobResponseBody {
	s.PageSize = &v
	return s
}

func (s *ListVideoSuperResolutionJobResponseBody) SetRequestId(v string) *ListVideoSuperResolutionJobResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListVideoSuperResolutionJobResponseBody) SetSuccess(v bool) *ListVideoSuperResolutionJobResponseBody {
	s.Success = &v
	return s
}

func (s *ListVideoSuperResolutionJobResponseBody) SetTotal(v int64) *ListVideoSuperResolutionJobResponseBody {
	s.Total = &v
	return s
}

func (s *ListVideoSuperResolutionJobResponseBody) Validate() error {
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

type ListVideoSuperResolutionJobResponseBodyJobs struct {
	// The actual algorithm tier that takes effect.
	//
	// This parameter is required.
	//
	// example:
	//
	// pro
	AlgoType *string `json:"AlgoType,omitempty" xml:"AlgoType,omitempty"`
	// The current processing stage. SUPER_RESOLUTION indicates video super resolution, and MEDIA_REGISTER indicates registering the video after super resolution.
	//
	// This parameter is required.
	//
	// example:
	//
	// MEDIA_REGISTER
	CurrentStep *string `json:"CurrentStep,omitempty" xml:"CurrentStep,omitempty"`
	// The error message that can be displayed to users. This field has a value only when the status is FAILED. The language is determined by the YikeLang parameter of the current query.
	//
	// example:
	//
	// The specified resource is not found
	DisplayErrorMessage *string `json:"DisplayErrorMessage,omitempty" xml:"DisplayErrorMessage,omitempty"`
	// The error code when the job fails.
	//
	// example:
	//
	// ResourceNotFound
	ErrorCode *string `json:"ErrorCode,omitempty" xml:"ErrorCode,omitempty"`
	// The common English description of the job failure. This field has a value only when the status is FAILED.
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
	// The business ID of the job, which is returned by the submit operation.
	//
	// This parameter is required.
	//
	// example:
	//
	// vsr_6219895b81ce472a93d28a7466ffa24e
	JobId *string `json:"JobId,omitempty" xml:"JobId,omitempty"`
	// The media asset ID of the source video when the job is submitted.
	//
	// This parameter is required.
	//
	// example:
	//
	// 29fe30a0efa971f1ae2a7937aca6df02
	MediaId *string `json:"MediaId,omitempty" xml:"MediaId,omitempty"`
	// The super resolution result. This parameter is returned when the job status is FINISHED, and is null in other statuses.
	Result *ListVideoSuperResolutionJobResponseBodyJobsResult `json:"Result,omitempty" xml:"Result,omitempty" type:"Struct"`
	// Provided when the job fails. A value of true indicates that the job can be resubmitted. A new ClientToken must be used to re-execute the job.
	//
	// example:
	//
	// false
	Retryable *bool `json:"Retryable,omitempty" xml:"Retryable,omitempty"`
	// The business status of the job. FINISHED indicates success, and FAILED indicates failure. A successful query does not mean that the job is successful. Valid values: CREATED, EXECUTING, FINISHED, and FAILED.
	//
	// This parameter is required.
	//
	// example:
	//
	// FINISHED
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// The actual enhancement strength that takes effect. The value is null for standard. If not specified for pro, the value is mid.
	//
	// example:
	//
	// mid
	Strength *string `json:"Strength,omitempty" xml:"Strength,omitempty"`
	// The actual effective output resolution of the short side in pixels.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1080
	TargetResolution *int32 `json:"TargetResolution,omitempty" xml:"TargetResolution,omitempty"`
	// The custom JSON string saved during submission. The value is null if this parameter is not passed.
	//
	// example:
	//
	// {"campaign":"spring-demo"}
	UserData *string `json:"UserData,omitempty" xml:"UserData,omitempty"`
}

func (s ListVideoSuperResolutionJobResponseBodyJobs) String() string {
	return dara.Prettify(s)
}

func (s ListVideoSuperResolutionJobResponseBodyJobs) GoString() string {
	return s.String()
}

func (s *ListVideoSuperResolutionJobResponseBodyJobs) GetAlgoType() *string {
	return s.AlgoType
}

func (s *ListVideoSuperResolutionJobResponseBodyJobs) GetCurrentStep() *string {
	return s.CurrentStep
}

func (s *ListVideoSuperResolutionJobResponseBodyJobs) GetDisplayErrorMessage() *string {
	return s.DisplayErrorMessage
}

func (s *ListVideoSuperResolutionJobResponseBodyJobs) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *ListVideoSuperResolutionJobResponseBodyJobs) GetErrorMessage() *string {
	return s.ErrorMessage
}

func (s *ListVideoSuperResolutionJobResponseBodyJobs) GetGmtCreateTime() *string {
	return s.GmtCreateTime
}

func (s *ListVideoSuperResolutionJobResponseBodyJobs) GetGmtModifiedTime() *string {
	return s.GmtModifiedTime
}

func (s *ListVideoSuperResolutionJobResponseBodyJobs) GetJobId() *string {
	return s.JobId
}

func (s *ListVideoSuperResolutionJobResponseBodyJobs) GetMediaId() *string {
	return s.MediaId
}

func (s *ListVideoSuperResolutionJobResponseBodyJobs) GetResult() *ListVideoSuperResolutionJobResponseBodyJobsResult {
	return s.Result
}

func (s *ListVideoSuperResolutionJobResponseBodyJobs) GetRetryable() *bool {
	return s.Retryable
}

func (s *ListVideoSuperResolutionJobResponseBodyJobs) GetStatus() *string {
	return s.Status
}

func (s *ListVideoSuperResolutionJobResponseBodyJobs) GetStrength() *string {
	return s.Strength
}

func (s *ListVideoSuperResolutionJobResponseBodyJobs) GetTargetResolution() *int32 {
	return s.TargetResolution
}

func (s *ListVideoSuperResolutionJobResponseBodyJobs) GetUserData() *string {
	return s.UserData
}

func (s *ListVideoSuperResolutionJobResponseBodyJobs) SetAlgoType(v string) *ListVideoSuperResolutionJobResponseBodyJobs {
	s.AlgoType = &v
	return s
}

func (s *ListVideoSuperResolutionJobResponseBodyJobs) SetCurrentStep(v string) *ListVideoSuperResolutionJobResponseBodyJobs {
	s.CurrentStep = &v
	return s
}

func (s *ListVideoSuperResolutionJobResponseBodyJobs) SetDisplayErrorMessage(v string) *ListVideoSuperResolutionJobResponseBodyJobs {
	s.DisplayErrorMessage = &v
	return s
}

func (s *ListVideoSuperResolutionJobResponseBodyJobs) SetErrorCode(v string) *ListVideoSuperResolutionJobResponseBodyJobs {
	s.ErrorCode = &v
	return s
}

func (s *ListVideoSuperResolutionJobResponseBodyJobs) SetErrorMessage(v string) *ListVideoSuperResolutionJobResponseBodyJobs {
	s.ErrorMessage = &v
	return s
}

func (s *ListVideoSuperResolutionJobResponseBodyJobs) SetGmtCreateTime(v string) *ListVideoSuperResolutionJobResponseBodyJobs {
	s.GmtCreateTime = &v
	return s
}

func (s *ListVideoSuperResolutionJobResponseBodyJobs) SetGmtModifiedTime(v string) *ListVideoSuperResolutionJobResponseBodyJobs {
	s.GmtModifiedTime = &v
	return s
}

func (s *ListVideoSuperResolutionJobResponseBodyJobs) SetJobId(v string) *ListVideoSuperResolutionJobResponseBodyJobs {
	s.JobId = &v
	return s
}

func (s *ListVideoSuperResolutionJobResponseBodyJobs) SetMediaId(v string) *ListVideoSuperResolutionJobResponseBodyJobs {
	s.MediaId = &v
	return s
}

func (s *ListVideoSuperResolutionJobResponseBodyJobs) SetResult(v *ListVideoSuperResolutionJobResponseBodyJobsResult) *ListVideoSuperResolutionJobResponseBodyJobs {
	s.Result = v
	return s
}

func (s *ListVideoSuperResolutionJobResponseBodyJobs) SetRetryable(v bool) *ListVideoSuperResolutionJobResponseBodyJobs {
	s.Retryable = &v
	return s
}

func (s *ListVideoSuperResolutionJobResponseBodyJobs) SetStatus(v string) *ListVideoSuperResolutionJobResponseBodyJobs {
	s.Status = &v
	return s
}

func (s *ListVideoSuperResolutionJobResponseBodyJobs) SetStrength(v string) *ListVideoSuperResolutionJobResponseBodyJobs {
	s.Strength = &v
	return s
}

func (s *ListVideoSuperResolutionJobResponseBodyJobs) SetTargetResolution(v int32) *ListVideoSuperResolutionJobResponseBodyJobs {
	s.TargetResolution = &v
	return s
}

func (s *ListVideoSuperResolutionJobResponseBodyJobs) SetUserData(v string) *ListVideoSuperResolutionJobResponseBodyJobs {
	s.UserData = &v
	return s
}

func (s *ListVideoSuperResolutionJobResponseBodyJobs) Validate() error {
	if s.Result != nil {
		if err := s.Result.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListVideoSuperResolutionJobResponseBodyJobsResult struct {
	// The new media asset ID of the output video. It is saved as a persistent identifier of the output.
	//
	// This parameter is required.
	//
	// example:
	//
	// 427b4e9c393871f1bbf333f728366402
	MediaId *string `json:"MediaId,omitempty" xml:"MediaId,omitempty"`
	// The temporary playback or download URL of the super-resolved video. If the URL is temporarily unavailable, this field can be null, and you can query it later by using MediaId.
	//
	// example:
	//
	// https://cdn.example.com/assets/2030/01/07/08/video/427b4e9c393871f1bbf333f728366402.mp4
	MediaUrl *string `json:"MediaUrl,omitempty" xml:"MediaUrl,omitempty"`
}

func (s ListVideoSuperResolutionJobResponseBodyJobsResult) String() string {
	return dara.Prettify(s)
}

func (s ListVideoSuperResolutionJobResponseBodyJobsResult) GoString() string {
	return s.String()
}

func (s *ListVideoSuperResolutionJobResponseBodyJobsResult) GetMediaId() *string {
	return s.MediaId
}

func (s *ListVideoSuperResolutionJobResponseBodyJobsResult) GetMediaUrl() *string {
	return s.MediaUrl
}

func (s *ListVideoSuperResolutionJobResponseBodyJobsResult) SetMediaId(v string) *ListVideoSuperResolutionJobResponseBodyJobsResult {
	s.MediaId = &v
	return s
}

func (s *ListVideoSuperResolutionJobResponseBodyJobsResult) SetMediaUrl(v string) *ListVideoSuperResolutionJobResponseBodyJobsResult {
	s.MediaUrl = &v
	return s
}

func (s *ListVideoSuperResolutionJobResponseBodyJobsResult) Validate() error {
	return dara.Validate(s)
}
