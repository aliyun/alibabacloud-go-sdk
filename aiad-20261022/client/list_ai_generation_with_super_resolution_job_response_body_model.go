// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListAiGenerationWithSuperResolutionJobResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetJobs(v []*ListAiGenerationWithSuperResolutionJobResponseBodyJobs) *ListAiGenerationWithSuperResolutionJobResponseBody
	GetJobs() []*ListAiGenerationWithSuperResolutionJobResponseBodyJobs
	SetPageNumber(v int32) *ListAiGenerationWithSuperResolutionJobResponseBody
	GetPageNumber() *int32
	SetPageSize(v int32) *ListAiGenerationWithSuperResolutionJobResponseBody
	GetPageSize() *int32
	SetRequestId(v string) *ListAiGenerationWithSuperResolutionJobResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *ListAiGenerationWithSuperResolutionJobResponseBody
	GetSuccess() *bool
	SetTotal(v int64) *ListAiGenerationWithSuperResolutionJobResponseBody
	GetTotal() *int64
}

type ListAiGenerationWithSuperResolutionJobResponseBody struct {
	// The tasks on the current page, sorted in descending order by creation time. An empty array is returned if no matching records are found.
	//
	// This parameter is required.
	Jobs []*ListAiGenerationWithSuperResolutionJobResponseBodyJobs `json:"Jobs,omitempty" xml:"Jobs,omitempty" type:"Repeated"`
	// The current page number.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The maximum number of tasks returned per page.
	//
	// This parameter is required.
	//
	// example:
	//
	// 20
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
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
	// The total number of tasks that match the filter conditions.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1
	Total *int64 `json:"Total,omitempty" xml:"Total,omitempty"`
}

func (s ListAiGenerationWithSuperResolutionJobResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListAiGenerationWithSuperResolutionJobResponseBody) GoString() string {
	return s.String()
}

func (s *ListAiGenerationWithSuperResolutionJobResponseBody) GetJobs() []*ListAiGenerationWithSuperResolutionJobResponseBodyJobs {
	return s.Jobs
}

func (s *ListAiGenerationWithSuperResolutionJobResponseBody) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *ListAiGenerationWithSuperResolutionJobResponseBody) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListAiGenerationWithSuperResolutionJobResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListAiGenerationWithSuperResolutionJobResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *ListAiGenerationWithSuperResolutionJobResponseBody) GetTotal() *int64 {
	return s.Total
}

func (s *ListAiGenerationWithSuperResolutionJobResponseBody) SetJobs(v []*ListAiGenerationWithSuperResolutionJobResponseBodyJobs) *ListAiGenerationWithSuperResolutionJobResponseBody {
	s.Jobs = v
	return s
}

func (s *ListAiGenerationWithSuperResolutionJobResponseBody) SetPageNumber(v int32) *ListAiGenerationWithSuperResolutionJobResponseBody {
	s.PageNumber = &v
	return s
}

func (s *ListAiGenerationWithSuperResolutionJobResponseBody) SetPageSize(v int32) *ListAiGenerationWithSuperResolutionJobResponseBody {
	s.PageSize = &v
	return s
}

func (s *ListAiGenerationWithSuperResolutionJobResponseBody) SetRequestId(v string) *ListAiGenerationWithSuperResolutionJobResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListAiGenerationWithSuperResolutionJobResponseBody) SetSuccess(v bool) *ListAiGenerationWithSuperResolutionJobResponseBody {
	s.Success = &v
	return s
}

func (s *ListAiGenerationWithSuperResolutionJobResponseBody) SetTotal(v int64) *ListAiGenerationWithSuperResolutionJobResponseBody {
	s.Total = &v
	return s
}

func (s *ListAiGenerationWithSuperResolutionJobResponseBody) Validate() error {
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

type ListAiGenerationWithSuperResolutionJobResponseBodyJobs struct {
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
	// The time when the task was created, in ISO 8601 format with a time zone.
	//
	// This parameter is required.
	//
	// Use the UTC time format: yyyy-MM-ddTHH:mmZ
	//
	// example:
	//
	// 2026-12-17T06:45:35.068+00:00
	GmtCreateTime *string `json:"GmtCreateTime,omitempty" xml:"GmtCreateTime,omitempty"`
	// The assets used for this generation. An empty array is returned for text-to-video.
	//
	// This parameter is required.
	InputAssets []*ListAiGenerationWithSuperResolutionJobResponseBodyJobsInputAssets `json:"InputAssets,omitempty" xml:"InputAssets,omitempty" type:"Repeated"`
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
	JobParams *ListAiGenerationWithSuperResolutionJobResponseBodyJobsJobParams `json:"JobParams,omitempty" xml:"JobParams,omitempty" type:"Struct"`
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
	// The list of final videos. It contains one video when the task status is Finished and an empty array in other states.
	//
	// This parameter is required.
	Outputs []*ListAiGenerationWithSuperResolutionJobResponseBodyJobsOutputs `json:"Outputs,omitempty" xml:"Outputs,omitempty" type:"Repeated"`
	// The task prompt.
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
	// The task status. Created indicates that the task is created. Executing indicates that the task is being processed. Finished indicates that the task is completed. Failed indicates that the task has failed.
	//
	// This parameter is required.
	//
	// example:
	//
	// Finished
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// The actual configuration used for this super-resolution.
	//
	// This parameter is required.
	SuperResolution *ListAiGenerationWithSuperResolutionJobResponseBodyJobsSuperResolution `json:"SuperResolution,omitempty" xml:"SuperResolution,omitempty" type:"Struct"`
}

func (s ListAiGenerationWithSuperResolutionJobResponseBodyJobs) String() string {
	return dara.Prettify(s)
}

func (s ListAiGenerationWithSuperResolutionJobResponseBodyJobs) GoString() string {
	return s.String()
}

func (s *ListAiGenerationWithSuperResolutionJobResponseBodyJobs) GetAspectRatio() *string {
	return s.AspectRatio
}

func (s *ListAiGenerationWithSuperResolutionJobResponseBodyJobs) GetDuration() *int32 {
	return s.Duration
}

func (s *ListAiGenerationWithSuperResolutionJobResponseBodyJobs) GetErrorMessage() *string {
	return s.ErrorMessage
}

func (s *ListAiGenerationWithSuperResolutionJobResponseBodyJobs) GetGmtCreateTime() *string {
	return s.GmtCreateTime
}

func (s *ListAiGenerationWithSuperResolutionJobResponseBodyJobs) GetInputAssets() []*ListAiGenerationWithSuperResolutionJobResponseBodyJobsInputAssets {
	return s.InputAssets
}

func (s *ListAiGenerationWithSuperResolutionJobResponseBodyJobs) GetJobId() *string {
	return s.JobId
}

func (s *ListAiGenerationWithSuperResolutionJobResponseBodyJobs) GetJobParams() *ListAiGenerationWithSuperResolutionJobResponseBodyJobsJobParams {
	return s.JobParams
}

func (s *ListAiGenerationWithSuperResolutionJobResponseBodyJobs) GetJobType() *string {
	return s.JobType
}

func (s *ListAiGenerationWithSuperResolutionJobResponseBodyJobs) GetModel() *string {
	return s.Model
}

func (s *ListAiGenerationWithSuperResolutionJobResponseBodyJobs) GetOutputs() []*ListAiGenerationWithSuperResolutionJobResponseBodyJobsOutputs {
	return s.Outputs
}

func (s *ListAiGenerationWithSuperResolutionJobResponseBodyJobs) GetPrompt() *string {
	return s.Prompt
}

func (s *ListAiGenerationWithSuperResolutionJobResponseBodyJobs) GetResolution() *string {
	return s.Resolution
}

func (s *ListAiGenerationWithSuperResolutionJobResponseBodyJobs) GetStatus() *string {
	return s.Status
}

func (s *ListAiGenerationWithSuperResolutionJobResponseBodyJobs) GetSuperResolution() *ListAiGenerationWithSuperResolutionJobResponseBodyJobsSuperResolution {
	return s.SuperResolution
}

func (s *ListAiGenerationWithSuperResolutionJobResponseBodyJobs) SetAspectRatio(v string) *ListAiGenerationWithSuperResolutionJobResponseBodyJobs {
	s.AspectRatio = &v
	return s
}

func (s *ListAiGenerationWithSuperResolutionJobResponseBodyJobs) SetDuration(v int32) *ListAiGenerationWithSuperResolutionJobResponseBodyJobs {
	s.Duration = &v
	return s
}

func (s *ListAiGenerationWithSuperResolutionJobResponseBodyJobs) SetErrorMessage(v string) *ListAiGenerationWithSuperResolutionJobResponseBodyJobs {
	s.ErrorMessage = &v
	return s
}

func (s *ListAiGenerationWithSuperResolutionJobResponseBodyJobs) SetGmtCreateTime(v string) *ListAiGenerationWithSuperResolutionJobResponseBodyJobs {
	s.GmtCreateTime = &v
	return s
}

func (s *ListAiGenerationWithSuperResolutionJobResponseBodyJobs) SetInputAssets(v []*ListAiGenerationWithSuperResolutionJobResponseBodyJobsInputAssets) *ListAiGenerationWithSuperResolutionJobResponseBodyJobs {
	s.InputAssets = v
	return s
}

func (s *ListAiGenerationWithSuperResolutionJobResponseBodyJobs) SetJobId(v string) *ListAiGenerationWithSuperResolutionJobResponseBodyJobs {
	s.JobId = &v
	return s
}

func (s *ListAiGenerationWithSuperResolutionJobResponseBodyJobs) SetJobParams(v *ListAiGenerationWithSuperResolutionJobResponseBodyJobsJobParams) *ListAiGenerationWithSuperResolutionJobResponseBodyJobs {
	s.JobParams = v
	return s
}

func (s *ListAiGenerationWithSuperResolutionJobResponseBodyJobs) SetJobType(v string) *ListAiGenerationWithSuperResolutionJobResponseBodyJobs {
	s.JobType = &v
	return s
}

func (s *ListAiGenerationWithSuperResolutionJobResponseBodyJobs) SetModel(v string) *ListAiGenerationWithSuperResolutionJobResponseBodyJobs {
	s.Model = &v
	return s
}

func (s *ListAiGenerationWithSuperResolutionJobResponseBodyJobs) SetOutputs(v []*ListAiGenerationWithSuperResolutionJobResponseBodyJobsOutputs) *ListAiGenerationWithSuperResolutionJobResponseBodyJobs {
	s.Outputs = v
	return s
}

func (s *ListAiGenerationWithSuperResolutionJobResponseBodyJobs) SetPrompt(v string) *ListAiGenerationWithSuperResolutionJobResponseBodyJobs {
	s.Prompt = &v
	return s
}

func (s *ListAiGenerationWithSuperResolutionJobResponseBodyJobs) SetResolution(v string) *ListAiGenerationWithSuperResolutionJobResponseBodyJobs {
	s.Resolution = &v
	return s
}

func (s *ListAiGenerationWithSuperResolutionJobResponseBodyJobs) SetStatus(v string) *ListAiGenerationWithSuperResolutionJobResponseBodyJobs {
	s.Status = &v
	return s
}

func (s *ListAiGenerationWithSuperResolutionJobResponseBodyJobs) SetSuperResolution(v *ListAiGenerationWithSuperResolutionJobResponseBodyJobsSuperResolution) *ListAiGenerationWithSuperResolutionJobResponseBodyJobs {
	s.SuperResolution = v
	return s
}

func (s *ListAiGenerationWithSuperResolutionJobResponseBodyJobs) Validate() error {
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

type ListAiGenerationWithSuperResolutionJobResponseBodyJobsInputAssets struct {
	// The asset index. Indexes under the same purpose are unique.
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
	// The purpose of this asset in the video generation process.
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

func (s ListAiGenerationWithSuperResolutionJobResponseBodyJobsInputAssets) String() string {
	return dara.Prettify(s)
}

func (s ListAiGenerationWithSuperResolutionJobResponseBodyJobsInputAssets) GoString() string {
	return s.String()
}

func (s *ListAiGenerationWithSuperResolutionJobResponseBodyJobsInputAssets) GetIndex() *int32 {
	return s.Index
}

func (s *ListAiGenerationWithSuperResolutionJobResponseBodyJobsInputAssets) GetMediaId() *string {
	return s.MediaId
}

func (s *ListAiGenerationWithSuperResolutionJobResponseBodyJobsInputAssets) GetSlot() *string {
	return s.Slot
}

func (s *ListAiGenerationWithSuperResolutionJobResponseBodyJobsInputAssets) GetUploadRecordId() *string {
	return s.UploadRecordId
}

func (s *ListAiGenerationWithSuperResolutionJobResponseBodyJobsInputAssets) SetIndex(v int32) *ListAiGenerationWithSuperResolutionJobResponseBodyJobsInputAssets {
	s.Index = &v
	return s
}

func (s *ListAiGenerationWithSuperResolutionJobResponseBodyJobsInputAssets) SetMediaId(v string) *ListAiGenerationWithSuperResolutionJobResponseBodyJobsInputAssets {
	s.MediaId = &v
	return s
}

func (s *ListAiGenerationWithSuperResolutionJobResponseBodyJobsInputAssets) SetSlot(v string) *ListAiGenerationWithSuperResolutionJobResponseBodyJobsInputAssets {
	s.Slot = &v
	return s
}

func (s *ListAiGenerationWithSuperResolutionJobResponseBodyJobsInputAssets) SetUploadRecordId(v string) *ListAiGenerationWithSuperResolutionJobResponseBodyJobsInputAssets {
	s.UploadRecordId = &v
	return s
}

func (s *ListAiGenerationWithSuperResolutionJobResponseBodyJobsInputAssets) Validate() error {
	return dara.Validate(s)
}

type ListAiGenerationWithSuperResolutionJobResponseBodyJobsJobParams struct {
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

func (s ListAiGenerationWithSuperResolutionJobResponseBodyJobsJobParams) String() string {
	return dara.Prettify(s)
}

func (s ListAiGenerationWithSuperResolutionJobResponseBodyJobsJobParams) GoString() string {
	return s.String()
}

func (s *ListAiGenerationWithSuperResolutionJobResponseBodyJobsJobParams) GetEnableAudio() *bool {
	return s.EnableAudio
}

func (s *ListAiGenerationWithSuperResolutionJobResponseBodyJobsJobParams) GetPromptExtend() *bool {
	return s.PromptExtend
}

func (s *ListAiGenerationWithSuperResolutionJobResponseBodyJobsJobParams) GetSeed() *int64 {
	return s.Seed
}

func (s *ListAiGenerationWithSuperResolutionJobResponseBodyJobsJobParams) GetWatermark() *bool {
	return s.Watermark
}

func (s *ListAiGenerationWithSuperResolutionJobResponseBodyJobsJobParams) SetEnableAudio(v bool) *ListAiGenerationWithSuperResolutionJobResponseBodyJobsJobParams {
	s.EnableAudio = &v
	return s
}

func (s *ListAiGenerationWithSuperResolutionJobResponseBodyJobsJobParams) SetPromptExtend(v bool) *ListAiGenerationWithSuperResolutionJobResponseBodyJobsJobParams {
	s.PromptExtend = &v
	return s
}

func (s *ListAiGenerationWithSuperResolutionJobResponseBodyJobsJobParams) SetSeed(v int64) *ListAiGenerationWithSuperResolutionJobResponseBodyJobsJobParams {
	s.Seed = &v
	return s
}

func (s *ListAiGenerationWithSuperResolutionJobResponseBodyJobsJobParams) SetWatermark(v bool) *ListAiGenerationWithSuperResolutionJobResponseBodyJobsJobParams {
	s.Watermark = &v
	return s
}

func (s *ListAiGenerationWithSuperResolutionJobResponseBodyJobsJobParams) Validate() error {
	return dara.Validate(s)
}

type ListAiGenerationWithSuperResolutionJobResponseBodyJobsOutputs struct {
	// The media asset ID of the video after super-resolution.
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

func (s ListAiGenerationWithSuperResolutionJobResponseBodyJobsOutputs) String() string {
	return dara.Prettify(s)
}

func (s ListAiGenerationWithSuperResolutionJobResponseBodyJobsOutputs) GoString() string {
	return s.String()
}

func (s *ListAiGenerationWithSuperResolutionJobResponseBodyJobsOutputs) GetMediaId() *string {
	return s.MediaId
}

func (s *ListAiGenerationWithSuperResolutionJobResponseBodyJobsOutputs) GetMediaUrl() *string {
	return s.MediaUrl
}

func (s *ListAiGenerationWithSuperResolutionJobResponseBodyJobsOutputs) SetMediaId(v string) *ListAiGenerationWithSuperResolutionJobResponseBodyJobsOutputs {
	s.MediaId = &v
	return s
}

func (s *ListAiGenerationWithSuperResolutionJobResponseBodyJobsOutputs) SetMediaUrl(v string) *ListAiGenerationWithSuperResolutionJobResponseBodyJobsOutputs {
	s.MediaUrl = &v
	return s
}

func (s *ListAiGenerationWithSuperResolutionJobResponseBodyJobsOutputs) Validate() error {
	return dara.Validate(s)
}

type ListAiGenerationWithSuperResolutionJobResponseBodyJobsSuperResolution struct {
	// The effective super-resolution algorithm.
	//
	// This parameter is required.
	//
	// example:
	//
	// pro
	AlgoType *string `json:"AlgoType,omitempty" xml:"AlgoType,omitempty"`
	// The enhancement strength. This parameter has a value only for the pro algorithm.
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

func (s ListAiGenerationWithSuperResolutionJobResponseBodyJobsSuperResolution) String() string {
	return dara.Prettify(s)
}

func (s ListAiGenerationWithSuperResolutionJobResponseBodyJobsSuperResolution) GoString() string {
	return s.String()
}

func (s *ListAiGenerationWithSuperResolutionJobResponseBodyJobsSuperResolution) GetAlgoType() *string {
	return s.AlgoType
}

func (s *ListAiGenerationWithSuperResolutionJobResponseBodyJobsSuperResolution) GetStrength() *string {
	return s.Strength
}

func (s *ListAiGenerationWithSuperResolutionJobResponseBodyJobsSuperResolution) GetTargetResolution() *int32 {
	return s.TargetResolution
}

func (s *ListAiGenerationWithSuperResolutionJobResponseBodyJobsSuperResolution) SetAlgoType(v string) *ListAiGenerationWithSuperResolutionJobResponseBodyJobsSuperResolution {
	s.AlgoType = &v
	return s
}

func (s *ListAiGenerationWithSuperResolutionJobResponseBodyJobsSuperResolution) SetStrength(v string) *ListAiGenerationWithSuperResolutionJobResponseBodyJobsSuperResolution {
	s.Strength = &v
	return s
}

func (s *ListAiGenerationWithSuperResolutionJobResponseBodyJobsSuperResolution) SetTargetResolution(v int32) *ListAiGenerationWithSuperResolutionJobResponseBodyJobsSuperResolution {
	s.TargetResolution = &v
	return s
}

func (s *ListAiGenerationWithSuperResolutionJobResponseBodyJobsSuperResolution) Validate() error {
	return dara.Validate(s)
}
