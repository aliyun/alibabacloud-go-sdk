// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetVideoEnhanceJobResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetArtifacts(v []*GetVideoEnhanceJobResponseBodyArtifacts) *GetVideoEnhanceJobResponseBody
	GetArtifacts() []*GetVideoEnhanceJobResponseBodyArtifacts
	SetJob(v *GetVideoEnhanceJobResponseBodyJob) *GetVideoEnhanceJobResponseBody
	GetJob() *GetVideoEnhanceJobResponseBodyJob
	SetPolling(v int32) *GetVideoEnhanceJobResponseBody
	GetPolling() *int32
	SetRequestId(v string) *GetVideoEnhanceJobResponseBody
	GetRequestId() *string
}

type GetVideoEnhanceJobResponseBody struct {
	// **[Deprecated]**.
	//
	// example:
	//
	// [{}]
	Artifacts []*GetVideoEnhanceJobResponseBodyArtifacts `json:"Artifacts,omitempty" xml:"Artifacts,omitempty" type:"Repeated"`
	// The job details.
	//
	// example:
	//
	// {}
	Job *GetVideoEnhanceJobResponseBodyJob `json:"Job,omitempty" xml:"Job,omitempty" type:"Struct"`
	// **[Deprecated]**.
	//
	// example:
	//
	// 2
	Polling *int32 `json:"Polling,omitempty" xml:"Polling,omitempty"`
	// RequestId
	//
	// example:
	//
	// ****63E8B7C7-4812-46AD-0FA56029AC86****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s GetVideoEnhanceJobResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetVideoEnhanceJobResponseBody) GoString() string {
	return s.String()
}

func (s *GetVideoEnhanceJobResponseBody) GetArtifacts() []*GetVideoEnhanceJobResponseBodyArtifacts {
	return s.Artifacts
}

func (s *GetVideoEnhanceJobResponseBody) GetJob() *GetVideoEnhanceJobResponseBodyJob {
	return s.Job
}

func (s *GetVideoEnhanceJobResponseBody) GetPolling() *int32 {
	return s.Polling
}

func (s *GetVideoEnhanceJobResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetVideoEnhanceJobResponseBody) SetArtifacts(v []*GetVideoEnhanceJobResponseBodyArtifacts) *GetVideoEnhanceJobResponseBody {
	s.Artifacts = v
	return s
}

func (s *GetVideoEnhanceJobResponseBody) SetJob(v *GetVideoEnhanceJobResponseBodyJob) *GetVideoEnhanceJobResponseBody {
	s.Job = v
	return s
}

func (s *GetVideoEnhanceJobResponseBody) SetPolling(v int32) *GetVideoEnhanceJobResponseBody {
	s.Polling = &v
	return s
}

func (s *GetVideoEnhanceJobResponseBody) SetRequestId(v string) *GetVideoEnhanceJobResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetVideoEnhanceJobResponseBody) Validate() error {
	if s.Artifacts != nil {
		for _, item := range s.Artifacts {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.Job != nil {
		if err := s.Job.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetVideoEnhanceJobResponseBodyArtifacts struct {
	// The artifact ID, which is the media asset ID. This parameter is returned only when the status is completed.
	//
	// example:
	//
	// xxxx77i16crgqtn96ip914bmixxxx
	AssetId *string `json:"AssetId,omitempty" xml:"AssetId,omitempty"`
	// The artifact name, which remains consistent across calls.
	//
	// example:
	//
	// test_pre
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The artifact status. Valid values: generating, completed, and failed.
	//
	// example:
	//
	// generating
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// The Asset Type (video).
	//
	// example:
	//
	// video
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s GetVideoEnhanceJobResponseBodyArtifacts) String() string {
	return dara.Prettify(s)
}

func (s GetVideoEnhanceJobResponseBodyArtifacts) GoString() string {
	return s.String()
}

func (s *GetVideoEnhanceJobResponseBodyArtifacts) GetAssetId() *string {
	return s.AssetId
}

func (s *GetVideoEnhanceJobResponseBodyArtifacts) GetName() *string {
	return s.Name
}

func (s *GetVideoEnhanceJobResponseBodyArtifacts) GetStatus() *string {
	return s.Status
}

func (s *GetVideoEnhanceJobResponseBodyArtifacts) GetType() *string {
	return s.Type
}

func (s *GetVideoEnhanceJobResponseBodyArtifacts) SetAssetId(v string) *GetVideoEnhanceJobResponseBodyArtifacts {
	s.AssetId = &v
	return s
}

func (s *GetVideoEnhanceJobResponseBodyArtifacts) SetName(v string) *GetVideoEnhanceJobResponseBodyArtifacts {
	s.Name = &v
	return s
}

func (s *GetVideoEnhanceJobResponseBodyArtifacts) SetStatus(v string) *GetVideoEnhanceJobResponseBodyArtifacts {
	s.Status = &v
	return s
}

func (s *GetVideoEnhanceJobResponseBodyArtifacts) SetType(v string) *GetVideoEnhanceJobResponseBodyArtifacts {
	s.Type = &v
	return s
}

func (s *GetVideoEnhanceJobResponseBodyArtifacts) Validate() error {
	return dara.Validate(s)
}

type GetVideoEnhanceJobResponseBodyJob struct {
	// The output codec. Valid values: H264 and H265.
	//
	// example:
	//
	// H264
	Codec *string `json:"Codec,omitempty" xml:"Codec,omitempty"`
	// The time when the task was created.
	//
	// example:
	//
	// 2026-11-06T02:06:00Z
	CreateTime *string `json:"CreateTime,omitempty" xml:"CreateTime,omitempty"`
	// The task result.
	//
	// example:
	//
	// {}
	EnhanceResult *GetVideoEnhanceJobResponseBodyJobEnhanceResult `json:"EnhanceResult,omitempty" xml:"EnhanceResult,omitempty" type:"Struct"`
	// The error code.
	//
	// example:
	//
	// 400
	ErrorCode *string `json:"ErrorCode,omitempty" xml:"ErrorCode,omitempty"`
	// The error message.
	//
	// example:
	//
	// Task processing failed.
	ErrorMessage *string `json:"ErrorMessage,omitempty" xml:"ErrorMessage,omitempty"`
	// The time when the task was completed.
	//
	// example:
	//
	// 2026-11-25T01:48:48Z
	FinishTime *string `json:"FinishTime,omitempty" xml:"FinishTime,omitempty"`
	// The input configuration.
	//
	// example:
	//
	// {"Type":"Media","Media":"xxxxxxxx"}
	Input *string `json:"Input,omitempty" xml:"Input,omitempty"`
	// The job ID.
	//
	// example:
	//
	// 0123456789abcdef0123456789abcdef
	JobId *string `json:"JobId,omitempty" xml:"JobId,omitempty"`
	// The output media asset ID.
	//
	// example:
	//
	// b2fae2e0ec6371f19b2ce6e7c4586001
	MediaId *string `json:"MediaId,omitempty" xml:"MediaId,omitempty"`
	// The enhancement model type. Valid value: WonderVSR-Pro.
	//
	// example:
	//
	// WonderVSR-Pro
	Model *string `json:"Model,omitempty" xml:"Model,omitempty"`
	// The job name.
	//
	// example:
	//
	// test
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The output configuration.
	//
	// example:
	//
	// {"Type":"Media"}
	Output *string `json:"Output,omitempty" xml:"Output,omitempty"`
	// The task progress. Valid values: 0 to 100.
	//
	// example:
	//
	// 89
	Progress *int32 `json:"Progress,omitempty" xml:"Progress,omitempty"`
	// The job status. Valid values:
	//
	// - Init: Initialized.
	//
	// - Processing: Running.
	//
	// - Success: Succeeded.
	//
	// - Fail: Failed.
	//
	// - Cancelled: Canceled.
	//
	// example:
	//
	// Processing
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// The time when the task was submitted.
	//
	// example:
	//
	// 2025-09-09T03:29:24Z
	SubmitTime *string `json:"SubmitTime,omitempty" xml:"SubmitTime,omitempty"`
	// The short edge of the target resolution.
	//
	// example:
	//
	// 720
	TargetShortEdge *int32 `json:"TargetShortEdge,omitempty" xml:"TargetShortEdge,omitempty"`
	// The user pass-through data.
	//
	// example:
	//
	// {}
	UserData *string `json:"UserData,omitempty" xml:"UserData,omitempty"`
}

func (s GetVideoEnhanceJobResponseBodyJob) String() string {
	return dara.Prettify(s)
}

func (s GetVideoEnhanceJobResponseBodyJob) GoString() string {
	return s.String()
}

func (s *GetVideoEnhanceJobResponseBodyJob) GetCodec() *string {
	return s.Codec
}

func (s *GetVideoEnhanceJobResponseBodyJob) GetCreateTime() *string {
	return s.CreateTime
}

func (s *GetVideoEnhanceJobResponseBodyJob) GetEnhanceResult() *GetVideoEnhanceJobResponseBodyJobEnhanceResult {
	return s.EnhanceResult
}

func (s *GetVideoEnhanceJobResponseBodyJob) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *GetVideoEnhanceJobResponseBodyJob) GetErrorMessage() *string {
	return s.ErrorMessage
}

func (s *GetVideoEnhanceJobResponseBodyJob) GetFinishTime() *string {
	return s.FinishTime
}

func (s *GetVideoEnhanceJobResponseBodyJob) GetInput() *string {
	return s.Input
}

func (s *GetVideoEnhanceJobResponseBodyJob) GetJobId() *string {
	return s.JobId
}

func (s *GetVideoEnhanceJobResponseBodyJob) GetMediaId() *string {
	return s.MediaId
}

func (s *GetVideoEnhanceJobResponseBodyJob) GetModel() *string {
	return s.Model
}

func (s *GetVideoEnhanceJobResponseBodyJob) GetName() *string {
	return s.Name
}

func (s *GetVideoEnhanceJobResponseBodyJob) GetOutput() *string {
	return s.Output
}

func (s *GetVideoEnhanceJobResponseBodyJob) GetProgress() *int32 {
	return s.Progress
}

func (s *GetVideoEnhanceJobResponseBodyJob) GetStatus() *string {
	return s.Status
}

func (s *GetVideoEnhanceJobResponseBodyJob) GetSubmitTime() *string {
	return s.SubmitTime
}

func (s *GetVideoEnhanceJobResponseBodyJob) GetTargetShortEdge() *int32 {
	return s.TargetShortEdge
}

func (s *GetVideoEnhanceJobResponseBodyJob) GetUserData() *string {
	return s.UserData
}

func (s *GetVideoEnhanceJobResponseBodyJob) SetCodec(v string) *GetVideoEnhanceJobResponseBodyJob {
	s.Codec = &v
	return s
}

func (s *GetVideoEnhanceJobResponseBodyJob) SetCreateTime(v string) *GetVideoEnhanceJobResponseBodyJob {
	s.CreateTime = &v
	return s
}

func (s *GetVideoEnhanceJobResponseBodyJob) SetEnhanceResult(v *GetVideoEnhanceJobResponseBodyJobEnhanceResult) *GetVideoEnhanceJobResponseBodyJob {
	s.EnhanceResult = v
	return s
}

func (s *GetVideoEnhanceJobResponseBodyJob) SetErrorCode(v string) *GetVideoEnhanceJobResponseBodyJob {
	s.ErrorCode = &v
	return s
}

func (s *GetVideoEnhanceJobResponseBodyJob) SetErrorMessage(v string) *GetVideoEnhanceJobResponseBodyJob {
	s.ErrorMessage = &v
	return s
}

func (s *GetVideoEnhanceJobResponseBodyJob) SetFinishTime(v string) *GetVideoEnhanceJobResponseBodyJob {
	s.FinishTime = &v
	return s
}

func (s *GetVideoEnhanceJobResponseBodyJob) SetInput(v string) *GetVideoEnhanceJobResponseBodyJob {
	s.Input = &v
	return s
}

func (s *GetVideoEnhanceJobResponseBodyJob) SetJobId(v string) *GetVideoEnhanceJobResponseBodyJob {
	s.JobId = &v
	return s
}

func (s *GetVideoEnhanceJobResponseBodyJob) SetMediaId(v string) *GetVideoEnhanceJobResponseBodyJob {
	s.MediaId = &v
	return s
}

func (s *GetVideoEnhanceJobResponseBodyJob) SetModel(v string) *GetVideoEnhanceJobResponseBodyJob {
	s.Model = &v
	return s
}

func (s *GetVideoEnhanceJobResponseBodyJob) SetName(v string) *GetVideoEnhanceJobResponseBodyJob {
	s.Name = &v
	return s
}

func (s *GetVideoEnhanceJobResponseBodyJob) SetOutput(v string) *GetVideoEnhanceJobResponseBodyJob {
	s.Output = &v
	return s
}

func (s *GetVideoEnhanceJobResponseBodyJob) SetProgress(v int32) *GetVideoEnhanceJobResponseBodyJob {
	s.Progress = &v
	return s
}

func (s *GetVideoEnhanceJobResponseBodyJob) SetStatus(v string) *GetVideoEnhanceJobResponseBodyJob {
	s.Status = &v
	return s
}

func (s *GetVideoEnhanceJobResponseBodyJob) SetSubmitTime(v string) *GetVideoEnhanceJobResponseBodyJob {
	s.SubmitTime = &v
	return s
}

func (s *GetVideoEnhanceJobResponseBodyJob) SetTargetShortEdge(v int32) *GetVideoEnhanceJobResponseBodyJob {
	s.TargetShortEdge = &v
	return s
}

func (s *GetVideoEnhanceJobResponseBodyJob) SetUserData(v string) *GetVideoEnhanceJobResponseBodyJob {
	s.UserData = &v
	return s
}

func (s *GetVideoEnhanceJobResponseBodyJob) Validate() error {
	if s.EnhanceResult != nil {
		if err := s.EnhanceResult.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetVideoEnhanceJobResponseBodyJobEnhanceResult struct {
	// The size of the output file, in bytes.
	//
	// example:
	//
	// 201
	FileSize *int64 `json:"FileSize,omitempty" xml:"FileSize,omitempty"`
	// The URL of the output file.
	//
	// example:
	//
	// http://xxxxxx
	OutputUrl *string `json:"OutputUrl,omitempty" xml:"OutputUrl,omitempty"`
	// The signed download URL.
	//
	// example:
	//
	// http://xxxxxx
	SignedUrl *string `json:"SignedUrl,omitempty" xml:"SignedUrl,omitempty"`
}

func (s GetVideoEnhanceJobResponseBodyJobEnhanceResult) String() string {
	return dara.Prettify(s)
}

func (s GetVideoEnhanceJobResponseBodyJobEnhanceResult) GoString() string {
	return s.String()
}

func (s *GetVideoEnhanceJobResponseBodyJobEnhanceResult) GetFileSize() *int64 {
	return s.FileSize
}

func (s *GetVideoEnhanceJobResponseBodyJobEnhanceResult) GetOutputUrl() *string {
	return s.OutputUrl
}

func (s *GetVideoEnhanceJobResponseBodyJobEnhanceResult) GetSignedUrl() *string {
	return s.SignedUrl
}

func (s *GetVideoEnhanceJobResponseBodyJobEnhanceResult) SetFileSize(v int64) *GetVideoEnhanceJobResponseBodyJobEnhanceResult {
	s.FileSize = &v
	return s
}

func (s *GetVideoEnhanceJobResponseBodyJobEnhanceResult) SetOutputUrl(v string) *GetVideoEnhanceJobResponseBodyJobEnhanceResult {
	s.OutputUrl = &v
	return s
}

func (s *GetVideoEnhanceJobResponseBodyJobEnhanceResult) SetSignedUrl(v string) *GetVideoEnhanceJobResponseBodyJobEnhanceResult {
	s.SignedUrl = &v
	return s
}

func (s *GetVideoEnhanceJobResponseBodyJobEnhanceResult) Validate() error {
	return dara.Validate(s)
}
