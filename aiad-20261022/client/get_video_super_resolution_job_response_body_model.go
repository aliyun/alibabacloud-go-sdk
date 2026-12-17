// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetVideoSuperResolutionJobResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetJob(v *GetVideoSuperResolutionJobResponseBodyJob) *GetVideoSuperResolutionJobResponseBody
	GetJob() *GetVideoSuperResolutionJobResponseBodyJob
	SetRequestId(v string) *GetVideoSuperResolutionJobResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *GetVideoSuperResolutionJobResponseBody
	GetSuccess() *bool
}

type GetVideoSuperResolutionJobResponseBody struct {
	// The job details.
	//
	// This parameter is required.
	Job *GetVideoSuperResolutionJobResponseBodyJob `json:"Job,omitempty" xml:"Job,omitempty" type:"Struct"`
	// The ID of the request.
	//
	// This parameter is required.
	//
	// example:
	//
	// C2F39EDC-5806-5A97-A254-CF6B63F43F57
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the request is successful. The value is true if the request is successful.
	//
	// This parameter is required.
	//
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s GetVideoSuperResolutionJobResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetVideoSuperResolutionJobResponseBody) GoString() string {
	return s.String()
}

func (s *GetVideoSuperResolutionJobResponseBody) GetJob() *GetVideoSuperResolutionJobResponseBodyJob {
	return s.Job
}

func (s *GetVideoSuperResolutionJobResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetVideoSuperResolutionJobResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *GetVideoSuperResolutionJobResponseBody) SetJob(v *GetVideoSuperResolutionJobResponseBodyJob) *GetVideoSuperResolutionJobResponseBody {
	s.Job = v
	return s
}

func (s *GetVideoSuperResolutionJobResponseBody) SetRequestId(v string) *GetVideoSuperResolutionJobResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetVideoSuperResolutionJobResponseBody) SetSuccess(v bool) *GetVideoSuperResolutionJobResponseBody {
	s.Success = &v
	return s
}

func (s *GetVideoSuperResolutionJobResponseBody) Validate() error {
	if s.Job != nil {
		if err := s.Job.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetVideoSuperResolutionJobResponseBodyJob struct {
	// The actual effective algorithm tier.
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
	// No relevant resources found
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
	// The super-resolution result. This is returned when the job status is FINISHED, and is null in other states.
	Result *GetVideoSuperResolutionJobResponseBodyJobResult `json:"Result,omitempty" xml:"Result,omitempty" type:"Struct"`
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
	// The actual effective enhancement strength. This value is null for standard. If not specified for pro, the value is mid.
	//
	// example:
	//
	// mid
	Strength *string `json:"Strength,omitempty" xml:"Strength,omitempty"`
	// The actual effective pixel count of the short side of the output.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1080
	TargetResolution *int32 `json:"TargetResolution,omitempty" xml:"TargetResolution,omitempty"`
	// The custom JSON string saved during submission. This value is null if not provided.
	//
	// example:
	//
	// {"campaign":"spring-demo"}
	UserData *string `json:"UserData,omitempty" xml:"UserData,omitempty"`
}

func (s GetVideoSuperResolutionJobResponseBodyJob) String() string {
	return dara.Prettify(s)
}

func (s GetVideoSuperResolutionJobResponseBodyJob) GoString() string {
	return s.String()
}

func (s *GetVideoSuperResolutionJobResponseBodyJob) GetAlgoType() *string {
	return s.AlgoType
}

func (s *GetVideoSuperResolutionJobResponseBodyJob) GetCurrentStep() *string {
	return s.CurrentStep
}

func (s *GetVideoSuperResolutionJobResponseBodyJob) GetDisplayErrorMessage() *string {
	return s.DisplayErrorMessage
}

func (s *GetVideoSuperResolutionJobResponseBodyJob) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *GetVideoSuperResolutionJobResponseBodyJob) GetErrorMessage() *string {
	return s.ErrorMessage
}

func (s *GetVideoSuperResolutionJobResponseBodyJob) GetGmtCreateTime() *string {
	return s.GmtCreateTime
}

func (s *GetVideoSuperResolutionJobResponseBodyJob) GetGmtModifiedTime() *string {
	return s.GmtModifiedTime
}

func (s *GetVideoSuperResolutionJobResponseBodyJob) GetJobId() *string {
	return s.JobId
}

func (s *GetVideoSuperResolutionJobResponseBodyJob) GetMediaId() *string {
	return s.MediaId
}

func (s *GetVideoSuperResolutionJobResponseBodyJob) GetResult() *GetVideoSuperResolutionJobResponseBodyJobResult {
	return s.Result
}

func (s *GetVideoSuperResolutionJobResponseBodyJob) GetRetryable() *bool {
	return s.Retryable
}

func (s *GetVideoSuperResolutionJobResponseBodyJob) GetStatus() *string {
	return s.Status
}

func (s *GetVideoSuperResolutionJobResponseBodyJob) GetStrength() *string {
	return s.Strength
}

func (s *GetVideoSuperResolutionJobResponseBodyJob) GetTargetResolution() *int32 {
	return s.TargetResolution
}

func (s *GetVideoSuperResolutionJobResponseBodyJob) GetUserData() *string {
	return s.UserData
}

func (s *GetVideoSuperResolutionJobResponseBodyJob) SetAlgoType(v string) *GetVideoSuperResolutionJobResponseBodyJob {
	s.AlgoType = &v
	return s
}

func (s *GetVideoSuperResolutionJobResponseBodyJob) SetCurrentStep(v string) *GetVideoSuperResolutionJobResponseBodyJob {
	s.CurrentStep = &v
	return s
}

func (s *GetVideoSuperResolutionJobResponseBodyJob) SetDisplayErrorMessage(v string) *GetVideoSuperResolutionJobResponseBodyJob {
	s.DisplayErrorMessage = &v
	return s
}

func (s *GetVideoSuperResolutionJobResponseBodyJob) SetErrorCode(v string) *GetVideoSuperResolutionJobResponseBodyJob {
	s.ErrorCode = &v
	return s
}

func (s *GetVideoSuperResolutionJobResponseBodyJob) SetErrorMessage(v string) *GetVideoSuperResolutionJobResponseBodyJob {
	s.ErrorMessage = &v
	return s
}

func (s *GetVideoSuperResolutionJobResponseBodyJob) SetGmtCreateTime(v string) *GetVideoSuperResolutionJobResponseBodyJob {
	s.GmtCreateTime = &v
	return s
}

func (s *GetVideoSuperResolutionJobResponseBodyJob) SetGmtModifiedTime(v string) *GetVideoSuperResolutionJobResponseBodyJob {
	s.GmtModifiedTime = &v
	return s
}

func (s *GetVideoSuperResolutionJobResponseBodyJob) SetJobId(v string) *GetVideoSuperResolutionJobResponseBodyJob {
	s.JobId = &v
	return s
}

func (s *GetVideoSuperResolutionJobResponseBodyJob) SetMediaId(v string) *GetVideoSuperResolutionJobResponseBodyJob {
	s.MediaId = &v
	return s
}

func (s *GetVideoSuperResolutionJobResponseBodyJob) SetResult(v *GetVideoSuperResolutionJobResponseBodyJobResult) *GetVideoSuperResolutionJobResponseBodyJob {
	s.Result = v
	return s
}

func (s *GetVideoSuperResolutionJobResponseBodyJob) SetRetryable(v bool) *GetVideoSuperResolutionJobResponseBodyJob {
	s.Retryable = &v
	return s
}

func (s *GetVideoSuperResolutionJobResponseBodyJob) SetStatus(v string) *GetVideoSuperResolutionJobResponseBodyJob {
	s.Status = &v
	return s
}

func (s *GetVideoSuperResolutionJobResponseBodyJob) SetStrength(v string) *GetVideoSuperResolutionJobResponseBodyJob {
	s.Strength = &v
	return s
}

func (s *GetVideoSuperResolutionJobResponseBodyJob) SetTargetResolution(v int32) *GetVideoSuperResolutionJobResponseBodyJob {
	s.TargetResolution = &v
	return s
}

func (s *GetVideoSuperResolutionJobResponseBodyJob) SetUserData(v string) *GetVideoSuperResolutionJobResponseBodyJob {
	s.UserData = &v
	return s
}

func (s *GetVideoSuperResolutionJobResponseBodyJob) Validate() error {
	if s.Result != nil {
		if err := s.Result.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetVideoSuperResolutionJobResponseBodyJobResult struct {
	// The new media asset ID of the output video. This is saved as a persistent identifier for the output.
	//
	// This parameter is required.
	//
	// example:
	//
	// 427b4e9c393871f1bbf333f728366402
	MediaId *string `json:"MediaId,omitempty" xml:"MediaId,omitempty"`
	// The temporary playback or download URL of the super-resolved video. This field can be null if the URL is temporarily unavailable. You can query it later by MediaId.
	//
	// example:
	//
	// https://cdn.example.com/assets/2030/01/07/08/video/427b4e9c393871f1bbf333f728366402.mp4
	MediaUrl *string `json:"MediaUrl,omitempty" xml:"MediaUrl,omitempty"`
}

func (s GetVideoSuperResolutionJobResponseBodyJobResult) String() string {
	return dara.Prettify(s)
}

func (s GetVideoSuperResolutionJobResponseBodyJobResult) GoString() string {
	return s.String()
}

func (s *GetVideoSuperResolutionJobResponseBodyJobResult) GetMediaId() *string {
	return s.MediaId
}

func (s *GetVideoSuperResolutionJobResponseBodyJobResult) GetMediaUrl() *string {
	return s.MediaUrl
}

func (s *GetVideoSuperResolutionJobResponseBodyJobResult) SetMediaId(v string) *GetVideoSuperResolutionJobResponseBodyJobResult {
	s.MediaId = &v
	return s
}

func (s *GetVideoSuperResolutionJobResponseBodyJobResult) SetMediaUrl(v string) *GetVideoSuperResolutionJobResponseBodyJobResult {
	s.MediaUrl = &v
	return s
}

func (s *GetVideoSuperResolutionJobResponseBodyJobResult) Validate() error {
	return dara.Validate(s)
}
