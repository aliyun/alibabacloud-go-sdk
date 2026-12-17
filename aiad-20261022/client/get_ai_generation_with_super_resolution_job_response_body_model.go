// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetAiGenerationWithSuperResolutionJobResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetJob(v *GetAiGenerationWithSuperResolutionJobResponseBodyJob) *GetAiGenerationWithSuperResolutionJobResponseBody
	GetJob() *GetAiGenerationWithSuperResolutionJobResponseBodyJob
	SetRequestId(v string) *GetAiGenerationWithSuperResolutionJobResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *GetAiGenerationWithSuperResolutionJobResponseBody
	GetSuccess() *bool
}

type GetAiGenerationWithSuperResolutionJobResponseBody struct {
	// The details of the video generation and automatic super-resolution task.
	//
	// This parameter is required.
	Job *GetAiGenerationWithSuperResolutionJobResponseBodyJob `json:"Job,omitempty" xml:"Job,omitempty" type:"Struct"`
	// The unique identifier of the request.
	//
	// This parameter is required.
	//
	// example:
	//
	// 6D3E1B7C-E307-5C00-A184-DFD5BC0EA564
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the request is successful. Check the task status for the execution result of the task.
	//
	// This parameter is required.
	//
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s GetAiGenerationWithSuperResolutionJobResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetAiGenerationWithSuperResolutionJobResponseBody) GoString() string {
	return s.String()
}

func (s *GetAiGenerationWithSuperResolutionJobResponseBody) GetJob() *GetAiGenerationWithSuperResolutionJobResponseBodyJob {
	return s.Job
}

func (s *GetAiGenerationWithSuperResolutionJobResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetAiGenerationWithSuperResolutionJobResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *GetAiGenerationWithSuperResolutionJobResponseBody) SetJob(v *GetAiGenerationWithSuperResolutionJobResponseBodyJob) *GetAiGenerationWithSuperResolutionJobResponseBody {
	s.Job = v
	return s
}

func (s *GetAiGenerationWithSuperResolutionJobResponseBody) SetRequestId(v string) *GetAiGenerationWithSuperResolutionJobResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetAiGenerationWithSuperResolutionJobResponseBody) SetSuccess(v bool) *GetAiGenerationWithSuperResolutionJobResponseBody {
	s.Success = &v
	return s
}

func (s *GetAiGenerationWithSuperResolutionJobResponseBody) Validate() error {
	if s.Job != nil {
		if err := s.Job.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetAiGenerationWithSuperResolutionJobResponseBodyJob struct {
	// The aspect ratio setting of the original video.
	//
	// This parameter is required.
	//
	// example:
	//
	// 16:9
	AspectRatio *string `json:"AspectRatio,omitempty" xml:"AspectRatio,omitempty"`
	// The duration of the original video, in seconds.
	//
	// This parameter is required.
	//
	// example:
	//
	// 5
	Duration *int32 `json:"Duration,omitempty" xml:"Duration,omitempty"`
	// The English error message returned when the task fails.
	//
	// example:
	//
	// An external service is temporarily unavailable
	ErrorMessage *string `json:"ErrorMessage,omitempty" xml:"ErrorMessage,omitempty"`
	// The time when the task was created, in ISO 8601 format with time zone.
	//
	// This parameter is required.
	//
	// Use the UTC time format: yyyy-MM-ddTHH:mmZ
	//
	// example:
	//
	// 2026-12-17T06:45:35.068+00:00
	GmtCreateTime *string `json:"GmtCreateTime,omitempty" xml:"GmtCreateTime,omitempty"`
	// The assets used for this generation. This is an empty array for text-to-video tasks.
	//
	// This parameter is required.
	InputAssets []*GetAiGenerationWithSuperResolutionJobResponseBodyJobInputAssets `json:"InputAssets,omitempty" xml:"InputAssets,omitempty" type:"Repeated"`
	// The ID of the task returned when the task is submitted.
	//
	// This parameter is required.
	//
	// example:
	//
	// agsr_548b051341e04d39833554ff55f0fceb
	JobId *string `json:"JobId,omitempty" xml:"JobId,omitempty"`
	// The model parameters used for this generation.
	//
	// This parameter is required.
	JobParams *GetAiGenerationWithSuperResolutionJobResponseBodyJobJobParams `json:"JobParams,omitempty" xml:"JobParams,omitempty" type:"Struct"`
	// The actual generation method.
	//
	// This parameter is required.
	//
	// example:
	//
	// image_to_video
	JobType *string `json:"JobType,omitempty" xml:"JobType,omitempty"`
	// The model used to generate the original video.
	//
	// This parameter is required.
	//
	// example:
	//
	// wan3.0-video-prime
	Model *string `json:"Model,omitempty" xml:"Model,omitempty"`
	// The list of final videos. This list contains one video when the task status is Finished, and is an empty array in other states.
	//
	// This parameter is required.
	Outputs []*GetAiGenerationWithSuperResolutionJobResponseBodyJobOutputs `json:"Outputs,omitempty" xml:"Outputs,omitempty" type:"Repeated"`
	// The prompt for the task.
	//
	// This parameter is required.
	//
	// example:
	//
	// A blue paper boat drifts slowly on the water surface, with the camera moving steadily forward
	Prompt *string `json:"Prompt,omitempty" xml:"Prompt,omitempty"`
	// The resolution of the original video.
	//
	// This parameter is required.
	//
	// example:
	//
	// 720P
	Resolution *string `json:"Resolution,omitempty" xml:"Resolution,omitempty"`
	// The status of the task. Created indicates that the task is created, Executing indicates that the task is being processed, Finished indicates that the task is completed, and Failed indicates that the task failed.
	//
	// This parameter is required.
	//
	// example:
	//
	// Finished
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// The actual configurations used for super-resolution.
	//
	// This parameter is required.
	SuperResolution *GetAiGenerationWithSuperResolutionJobResponseBodyJobSuperResolution `json:"SuperResolution,omitempty" xml:"SuperResolution,omitempty" type:"Struct"`
}

func (s GetAiGenerationWithSuperResolutionJobResponseBodyJob) String() string {
	return dara.Prettify(s)
}

func (s GetAiGenerationWithSuperResolutionJobResponseBodyJob) GoString() string {
	return s.String()
}

func (s *GetAiGenerationWithSuperResolutionJobResponseBodyJob) GetAspectRatio() *string {
	return s.AspectRatio
}

func (s *GetAiGenerationWithSuperResolutionJobResponseBodyJob) GetDuration() *int32 {
	return s.Duration
}

func (s *GetAiGenerationWithSuperResolutionJobResponseBodyJob) GetErrorMessage() *string {
	return s.ErrorMessage
}

func (s *GetAiGenerationWithSuperResolutionJobResponseBodyJob) GetGmtCreateTime() *string {
	return s.GmtCreateTime
}

func (s *GetAiGenerationWithSuperResolutionJobResponseBodyJob) GetInputAssets() []*GetAiGenerationWithSuperResolutionJobResponseBodyJobInputAssets {
	return s.InputAssets
}

func (s *GetAiGenerationWithSuperResolutionJobResponseBodyJob) GetJobId() *string {
	return s.JobId
}

func (s *GetAiGenerationWithSuperResolutionJobResponseBodyJob) GetJobParams() *GetAiGenerationWithSuperResolutionJobResponseBodyJobJobParams {
	return s.JobParams
}

func (s *GetAiGenerationWithSuperResolutionJobResponseBodyJob) GetJobType() *string {
	return s.JobType
}

func (s *GetAiGenerationWithSuperResolutionJobResponseBodyJob) GetModel() *string {
	return s.Model
}

func (s *GetAiGenerationWithSuperResolutionJobResponseBodyJob) GetOutputs() []*GetAiGenerationWithSuperResolutionJobResponseBodyJobOutputs {
	return s.Outputs
}

func (s *GetAiGenerationWithSuperResolutionJobResponseBodyJob) GetPrompt() *string {
	return s.Prompt
}

func (s *GetAiGenerationWithSuperResolutionJobResponseBodyJob) GetResolution() *string {
	return s.Resolution
}

func (s *GetAiGenerationWithSuperResolutionJobResponseBodyJob) GetStatus() *string {
	return s.Status
}

func (s *GetAiGenerationWithSuperResolutionJobResponseBodyJob) GetSuperResolution() *GetAiGenerationWithSuperResolutionJobResponseBodyJobSuperResolution {
	return s.SuperResolution
}

func (s *GetAiGenerationWithSuperResolutionJobResponseBodyJob) SetAspectRatio(v string) *GetAiGenerationWithSuperResolutionJobResponseBodyJob {
	s.AspectRatio = &v
	return s
}

func (s *GetAiGenerationWithSuperResolutionJobResponseBodyJob) SetDuration(v int32) *GetAiGenerationWithSuperResolutionJobResponseBodyJob {
	s.Duration = &v
	return s
}

func (s *GetAiGenerationWithSuperResolutionJobResponseBodyJob) SetErrorMessage(v string) *GetAiGenerationWithSuperResolutionJobResponseBodyJob {
	s.ErrorMessage = &v
	return s
}

func (s *GetAiGenerationWithSuperResolutionJobResponseBodyJob) SetGmtCreateTime(v string) *GetAiGenerationWithSuperResolutionJobResponseBodyJob {
	s.GmtCreateTime = &v
	return s
}

func (s *GetAiGenerationWithSuperResolutionJobResponseBodyJob) SetInputAssets(v []*GetAiGenerationWithSuperResolutionJobResponseBodyJobInputAssets) *GetAiGenerationWithSuperResolutionJobResponseBodyJob {
	s.InputAssets = v
	return s
}

func (s *GetAiGenerationWithSuperResolutionJobResponseBodyJob) SetJobId(v string) *GetAiGenerationWithSuperResolutionJobResponseBodyJob {
	s.JobId = &v
	return s
}

func (s *GetAiGenerationWithSuperResolutionJobResponseBodyJob) SetJobParams(v *GetAiGenerationWithSuperResolutionJobResponseBodyJobJobParams) *GetAiGenerationWithSuperResolutionJobResponseBodyJob {
	s.JobParams = v
	return s
}

func (s *GetAiGenerationWithSuperResolutionJobResponseBodyJob) SetJobType(v string) *GetAiGenerationWithSuperResolutionJobResponseBodyJob {
	s.JobType = &v
	return s
}

func (s *GetAiGenerationWithSuperResolutionJobResponseBodyJob) SetModel(v string) *GetAiGenerationWithSuperResolutionJobResponseBodyJob {
	s.Model = &v
	return s
}

func (s *GetAiGenerationWithSuperResolutionJobResponseBodyJob) SetOutputs(v []*GetAiGenerationWithSuperResolutionJobResponseBodyJobOutputs) *GetAiGenerationWithSuperResolutionJobResponseBodyJob {
	s.Outputs = v
	return s
}

func (s *GetAiGenerationWithSuperResolutionJobResponseBodyJob) SetPrompt(v string) *GetAiGenerationWithSuperResolutionJobResponseBodyJob {
	s.Prompt = &v
	return s
}

func (s *GetAiGenerationWithSuperResolutionJobResponseBodyJob) SetResolution(v string) *GetAiGenerationWithSuperResolutionJobResponseBodyJob {
	s.Resolution = &v
	return s
}

func (s *GetAiGenerationWithSuperResolutionJobResponseBodyJob) SetStatus(v string) *GetAiGenerationWithSuperResolutionJobResponseBodyJob {
	s.Status = &v
	return s
}

func (s *GetAiGenerationWithSuperResolutionJobResponseBodyJob) SetSuperResolution(v *GetAiGenerationWithSuperResolutionJobResponseBodyJobSuperResolution) *GetAiGenerationWithSuperResolutionJobResponseBodyJob {
	s.SuperResolution = v
	return s
}

func (s *GetAiGenerationWithSuperResolutionJobResponseBodyJob) Validate() error {
	if s.InputAssets != nil {
		for _, item := range s.InputAssets {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.JobParams != nil {
		if err := s.JobParams.Validate(); err != nil {
			return err
		}
	}
	if s.Outputs != nil {
		for _, item := range s.Outputs {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.SuperResolution != nil {
		if err := s.SuperResolution.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetAiGenerationWithSuperResolutionJobResponseBodyJobInputAssets struct {
	// The index of the asset. Indexes are unique within the same purpose.
	//
	// This parameter is required.
	//
	// example:
	//
	// 0
	Index *int32 `json:"Index,omitempty" xml:"Index,omitempty"`
	// The ID of the asset used to generate the original video.
	//
	// This parameter is required.
	//
	// example:
	//
	// d4eb4610c6f271f1a20de6e6c4586301
	MediaId *string `json:"MediaId,omitempty" xml:"MediaId,omitempty"`
	// The purpose of the asset in the video generation process.
	//
	// This parameter is required.
	//
	// example:
	//
	// first_frame
	Slot *string `json:"Slot,omitempty" xml:"Slot,omitempty"`
	// The ID of the upload record provided when the task is submitted.
	//
	// example:
	//
	// upl_ed0a64b584be4f97911a252435e4f3aa
	UploadRecordId *string `json:"UploadRecordId,omitempty" xml:"UploadRecordId,omitempty"`
}

func (s GetAiGenerationWithSuperResolutionJobResponseBodyJobInputAssets) String() string {
	return dara.Prettify(s)
}

func (s GetAiGenerationWithSuperResolutionJobResponseBodyJobInputAssets) GoString() string {
	return s.String()
}

func (s *GetAiGenerationWithSuperResolutionJobResponseBodyJobInputAssets) GetIndex() *int32 {
	return s.Index
}

func (s *GetAiGenerationWithSuperResolutionJobResponseBodyJobInputAssets) GetMediaId() *string {
	return s.MediaId
}

func (s *GetAiGenerationWithSuperResolutionJobResponseBodyJobInputAssets) GetSlot() *string {
	return s.Slot
}

func (s *GetAiGenerationWithSuperResolutionJobResponseBodyJobInputAssets) GetUploadRecordId() *string {
	return s.UploadRecordId
}

func (s *GetAiGenerationWithSuperResolutionJobResponseBodyJobInputAssets) SetIndex(v int32) *GetAiGenerationWithSuperResolutionJobResponseBodyJobInputAssets {
	s.Index = &v
	return s
}

func (s *GetAiGenerationWithSuperResolutionJobResponseBodyJobInputAssets) SetMediaId(v string) *GetAiGenerationWithSuperResolutionJobResponseBodyJobInputAssets {
	s.MediaId = &v
	return s
}

func (s *GetAiGenerationWithSuperResolutionJobResponseBodyJobInputAssets) SetSlot(v string) *GetAiGenerationWithSuperResolutionJobResponseBodyJobInputAssets {
	s.Slot = &v
	return s
}

func (s *GetAiGenerationWithSuperResolutionJobResponseBodyJobInputAssets) SetUploadRecordId(v string) *GetAiGenerationWithSuperResolutionJobResponseBodyJobInputAssets {
	s.UploadRecordId = &v
	return s
}

func (s *GetAiGenerationWithSuperResolutionJobResponseBodyJobInputAssets) Validate() error {
	return dara.Validate(s)
}

type GetAiGenerationWithSuperResolutionJobResponseBodyJobJobParams struct {
	// Specifies whether to generate audio.
	//
	// example:
	//
	// true
	EnableAudio *bool `json:"EnableAudio,omitempty" xml:"EnableAudio,omitempty"`
	// Specifies whether to automatically expand the prompt. This parameter applies only to the Wan 3.0 series.
	//
	// example:
	//
	// true
	PromptExtend *bool `json:"PromptExtend,omitempty" xml:"PromptExtend,omitempty"`
	// The random seed. This parameter applies only to the Wan 3.0 series.
	//
	// example:
	//
	// 58342031
	Seed *int64 `json:"Seed,omitempty" xml:"Seed,omitempty"`
	// Specifies whether to enable the model watermark when generating the original video.
	//
	// example:
	//
	// false
	Watermark *bool `json:"Watermark,omitempty" xml:"Watermark,omitempty"`
}

func (s GetAiGenerationWithSuperResolutionJobResponseBodyJobJobParams) String() string {
	return dara.Prettify(s)
}

func (s GetAiGenerationWithSuperResolutionJobResponseBodyJobJobParams) GoString() string {
	return s.String()
}

func (s *GetAiGenerationWithSuperResolutionJobResponseBodyJobJobParams) GetEnableAudio() *bool {
	return s.EnableAudio
}

func (s *GetAiGenerationWithSuperResolutionJobResponseBodyJobJobParams) GetPromptExtend() *bool {
	return s.PromptExtend
}

func (s *GetAiGenerationWithSuperResolutionJobResponseBodyJobJobParams) GetSeed() *int64 {
	return s.Seed
}

func (s *GetAiGenerationWithSuperResolutionJobResponseBodyJobJobParams) GetWatermark() *bool {
	return s.Watermark
}

func (s *GetAiGenerationWithSuperResolutionJobResponseBodyJobJobParams) SetEnableAudio(v bool) *GetAiGenerationWithSuperResolutionJobResponseBodyJobJobParams {
	s.EnableAudio = &v
	return s
}

func (s *GetAiGenerationWithSuperResolutionJobResponseBodyJobJobParams) SetPromptExtend(v bool) *GetAiGenerationWithSuperResolutionJobResponseBodyJobJobParams {
	s.PromptExtend = &v
	return s
}

func (s *GetAiGenerationWithSuperResolutionJobResponseBodyJobJobParams) SetSeed(v int64) *GetAiGenerationWithSuperResolutionJobResponseBodyJobJobParams {
	s.Seed = &v
	return s
}

func (s *GetAiGenerationWithSuperResolutionJobResponseBodyJobJobParams) SetWatermark(v bool) *GetAiGenerationWithSuperResolutionJobResponseBodyJobJobParams {
	s.Watermark = &v
	return s
}

func (s *GetAiGenerationWithSuperResolutionJobResponseBodyJobJobParams) Validate() error {
	return dara.Validate(s)
}

type GetAiGenerationWithSuperResolutionJobResponseBodyJobOutputs struct {
	// The media asset ID of the super-resolution video.
	//
	// This parameter is required.
	//
	// example:
	//
	// 65a43af0d9e471f1bf8af6e7e57a6602
	MediaId *string `json:"MediaId,omitempty" xml:"MediaId,omitempty"`
	// The temporary playback or download URL of the final video. This field can be null if the URL is temporarily unavailable.
	//
	// example:
	//
	// https://media.example.com/video/65a43af0d9e471f1bf8af6e7e57a6602.mp4
	MediaUrl *string `json:"MediaUrl,omitempty" xml:"MediaUrl,omitempty"`
}

func (s GetAiGenerationWithSuperResolutionJobResponseBodyJobOutputs) String() string {
	return dara.Prettify(s)
}

func (s GetAiGenerationWithSuperResolutionJobResponseBodyJobOutputs) GoString() string {
	return s.String()
}

func (s *GetAiGenerationWithSuperResolutionJobResponseBodyJobOutputs) GetMediaId() *string {
	return s.MediaId
}

func (s *GetAiGenerationWithSuperResolutionJobResponseBodyJobOutputs) GetMediaUrl() *string {
	return s.MediaUrl
}

func (s *GetAiGenerationWithSuperResolutionJobResponseBodyJobOutputs) SetMediaId(v string) *GetAiGenerationWithSuperResolutionJobResponseBodyJobOutputs {
	s.MediaId = &v
	return s
}

func (s *GetAiGenerationWithSuperResolutionJobResponseBodyJobOutputs) SetMediaUrl(v string) *GetAiGenerationWithSuperResolutionJobResponseBodyJobOutputs {
	s.MediaUrl = &v
	return s
}

func (s *GetAiGenerationWithSuperResolutionJobResponseBodyJobOutputs) Validate() error {
	return dara.Validate(s)
}

type GetAiGenerationWithSuperResolutionJobResponseBodyJobSuperResolution struct {
	// The effective super-resolution algorithm.
	//
	// This parameter is required.
	//
	// example:
	//
	// pro
	AlgoType *string `json:"AlgoType,omitempty" xml:"AlgoType,omitempty"`
	// The enhancement strength. This parameter has a value only when the pro algorithm is used.
	//
	// example:
	//
	// mid
	Strength *string `json:"Strength,omitempty" xml:"Strength,omitempty"`
	// The target number of pixels for the short side of the final video.
	//
	// This parameter is required.
	//
	// example:
	//
	// 2160
	TargetResolution *int32 `json:"TargetResolution,omitempty" xml:"TargetResolution,omitempty"`
}

func (s GetAiGenerationWithSuperResolutionJobResponseBodyJobSuperResolution) String() string {
	return dara.Prettify(s)
}

func (s GetAiGenerationWithSuperResolutionJobResponseBodyJobSuperResolution) GoString() string {
	return s.String()
}

func (s *GetAiGenerationWithSuperResolutionJobResponseBodyJobSuperResolution) GetAlgoType() *string {
	return s.AlgoType
}

func (s *GetAiGenerationWithSuperResolutionJobResponseBodyJobSuperResolution) GetStrength() *string {
	return s.Strength
}

func (s *GetAiGenerationWithSuperResolutionJobResponseBodyJobSuperResolution) GetTargetResolution() *int32 {
	return s.TargetResolution
}

func (s *GetAiGenerationWithSuperResolutionJobResponseBodyJobSuperResolution) SetAlgoType(v string) *GetAiGenerationWithSuperResolutionJobResponseBodyJobSuperResolution {
	s.AlgoType = &v
	return s
}

func (s *GetAiGenerationWithSuperResolutionJobResponseBodyJobSuperResolution) SetStrength(v string) *GetAiGenerationWithSuperResolutionJobResponseBodyJobSuperResolution {
	s.Strength = &v
	return s
}

func (s *GetAiGenerationWithSuperResolutionJobResponseBodyJobSuperResolution) SetTargetResolution(v int32) *GetAiGenerationWithSuperResolutionJobResponseBodyJobSuperResolution {
	s.TargetResolution = &v
	return s
}

func (s *GetAiGenerationWithSuperResolutionJobResponseBodyJobSuperResolution) Validate() error {
	return dara.Validate(s)
}
