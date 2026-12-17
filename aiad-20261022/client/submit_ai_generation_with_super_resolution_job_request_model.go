// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSubmitAiGenerationWithSuperResolutionJobRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAspectRatio(v string) *SubmitAiGenerationWithSuperResolutionJobRequest
	GetAspectRatio() *string
	SetClientToken(v string) *SubmitAiGenerationWithSuperResolutionJobRequest
	GetClientToken() *string
	SetDuration(v int32) *SubmitAiGenerationWithSuperResolutionJobRequest
	GetDuration() *int32
	SetInputAssets(v []*SubmitAiGenerationWithSuperResolutionJobRequestInputAssets) *SubmitAiGenerationWithSuperResolutionJobRequest
	GetInputAssets() []*SubmitAiGenerationWithSuperResolutionJobRequestInputAssets
	SetJobParams(v *SubmitAiGenerationWithSuperResolutionJobRequestJobParams) *SubmitAiGenerationWithSuperResolutionJobRequest
	GetJobParams() *SubmitAiGenerationWithSuperResolutionJobRequestJobParams
	SetJobType(v string) *SubmitAiGenerationWithSuperResolutionJobRequest
	GetJobType() *string
	SetModel(v string) *SubmitAiGenerationWithSuperResolutionJobRequest
	GetModel() *string
	SetPrompt(v string) *SubmitAiGenerationWithSuperResolutionJobRequest
	GetPrompt() *string
	SetResolution(v string) *SubmitAiGenerationWithSuperResolutionJobRequest
	GetResolution() *string
	SetSuperResolution(v *SubmitAiGenerationWithSuperResolutionJobRequestSuperResolution) *SubmitAiGenerationWithSuperResolutionJobRequest
	GetSuperResolution() *SubmitAiGenerationWithSuperResolutionJobRequestSuperResolution
}

type SubmitAiGenerationWithSuperResolutionJobRequest struct {
	// The aspect ratio of the original video. A value of adaptive indicates an adaptive aspect ratio. If omitted, the default value of the selected model is used.
	//
	// example:
	//
	// 16:9
	AspectRatio *string `json:"AspectRatio,omitempty" xml:"AspectRatio,omitempty"`
	// The idempotency token. It can contain up to 128 characters and cannot contain control characters. Reuse the original value when retrying. Even if other parameters change, the same token still returns the job ID of the first submission. Use a new value when creating a new job.
	//
	// example:
	//
	// e82480b0-a497-4c8c-a156-a96f44484ee1
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// The duration of the original video, in seconds. The HappyWan series supports 2 to 45 seconds, and the Wan 3.0 series supports 2 to 30 seconds. The specific value range and default value depend on the selected model and generation method.
	//
	// example:
	//
	// 5
	Duration *int32 `json:"Duration,omitempty" xml:"Duration,omitempty"`
	// The list of input materials. Do not pass this parameter for text_to_video. Pass one first-frame image for image_to_video. Pass one first-frame image and one last-frame image for first_last_frame. Pass 1 to 20 reference materials in total for reference_to_video. The maximum number of each type depends on the model.
	InputAssets []*SubmitAiGenerationWithSuperResolutionJobRequestInputAssets `json:"InputAssets,omitempty" xml:"InputAssets,omitempty" type:"Repeated"`
	// The generation parameters for the original video. The HappyWan series supports EnableAudio and Watermark. The Wan 3.0 series also supports Seed and PromptExtend.
	JobParams *SubmitAiGenerationWithSuperResolutionJobRequestJobParams `json:"JobParams,omitempty" xml:"JobParams,omitempty" type:"Struct"`
	// The generation method for the original video. Provide the corresponding InputAssets materials based on the selected method.
	//
	// This parameter is required.
	//
	// example:
	//
	// image_to_video
	JobType *string `json:"JobType,omitempty" xml:"JobType,omitempty"`
	// The model used to generate the original video. Valid values: happywan, happywan-prime, wan3.0-video, and wan3.0-video-prime. The available models and their supported generation methods depend on the current environment.
	//
	// This parameter is required.
	//
	// example:
	//
	// wan3.0-video-prime
	Model *string `json:"Model,omitempty" xml:"Model,omitempty"`
	// The prompt used to generate the video. It cannot be entirely blank and can contain up to 10,000 characters.
	//
	// This parameter is required.
	//
	// example:
	//
	// A blue paper boat drifts slowly on the water surface, with the camera moving steadily forward
	Prompt *string `json:"Prompt,omitempty" xml:"Prompt,omitempty"`
	// The resolution of the original video. Valid values: 480P, 720P, and 1080P. If omitted, the default value for the selected model and generation method is used.
	//
	// example:
	//
	// 720P
	Resolution *string `json:"Resolution,omitempty" xml:"Resolution,omitempty"`
	// The parameters for performing super-resolution on the generated video. TargetResolution must be specified.
	//
	// This parameter is required.
	SuperResolution *SubmitAiGenerationWithSuperResolutionJobRequestSuperResolution `json:"SuperResolution,omitempty" xml:"SuperResolution,omitempty" type:"Struct"`
}

func (s SubmitAiGenerationWithSuperResolutionJobRequest) String() string {
	return dara.Prettify(s)
}

func (s SubmitAiGenerationWithSuperResolutionJobRequest) GoString() string {
	return s.String()
}

func (s *SubmitAiGenerationWithSuperResolutionJobRequest) GetAspectRatio() *string {
	return s.AspectRatio
}

func (s *SubmitAiGenerationWithSuperResolutionJobRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *SubmitAiGenerationWithSuperResolutionJobRequest) GetDuration() *int32 {
	return s.Duration
}

func (s *SubmitAiGenerationWithSuperResolutionJobRequest) GetInputAssets() []*SubmitAiGenerationWithSuperResolutionJobRequestInputAssets {
	return s.InputAssets
}

func (s *SubmitAiGenerationWithSuperResolutionJobRequest) GetJobParams() *SubmitAiGenerationWithSuperResolutionJobRequestJobParams {
	return s.JobParams
}

func (s *SubmitAiGenerationWithSuperResolutionJobRequest) GetJobType() *string {
	return s.JobType
}

func (s *SubmitAiGenerationWithSuperResolutionJobRequest) GetModel() *string {
	return s.Model
}

func (s *SubmitAiGenerationWithSuperResolutionJobRequest) GetPrompt() *string {
	return s.Prompt
}

func (s *SubmitAiGenerationWithSuperResolutionJobRequest) GetResolution() *string {
	return s.Resolution
}

func (s *SubmitAiGenerationWithSuperResolutionJobRequest) GetSuperResolution() *SubmitAiGenerationWithSuperResolutionJobRequestSuperResolution {
	return s.SuperResolution
}

func (s *SubmitAiGenerationWithSuperResolutionJobRequest) SetAspectRatio(v string) *SubmitAiGenerationWithSuperResolutionJobRequest {
	s.AspectRatio = &v
	return s
}

func (s *SubmitAiGenerationWithSuperResolutionJobRequest) SetClientToken(v string) *SubmitAiGenerationWithSuperResolutionJobRequest {
	s.ClientToken = &v
	return s
}

func (s *SubmitAiGenerationWithSuperResolutionJobRequest) SetDuration(v int32) *SubmitAiGenerationWithSuperResolutionJobRequest {
	s.Duration = &v
	return s
}

func (s *SubmitAiGenerationWithSuperResolutionJobRequest) SetInputAssets(v []*SubmitAiGenerationWithSuperResolutionJobRequestInputAssets) *SubmitAiGenerationWithSuperResolutionJobRequest {
	s.InputAssets = v
	return s
}

func (s *SubmitAiGenerationWithSuperResolutionJobRequest) SetJobParams(v *SubmitAiGenerationWithSuperResolutionJobRequestJobParams) *SubmitAiGenerationWithSuperResolutionJobRequest {
	s.JobParams = v
	return s
}

func (s *SubmitAiGenerationWithSuperResolutionJobRequest) SetJobType(v string) *SubmitAiGenerationWithSuperResolutionJobRequest {
	s.JobType = &v
	return s
}

func (s *SubmitAiGenerationWithSuperResolutionJobRequest) SetModel(v string) *SubmitAiGenerationWithSuperResolutionJobRequest {
	s.Model = &v
	return s
}

func (s *SubmitAiGenerationWithSuperResolutionJobRequest) SetPrompt(v string) *SubmitAiGenerationWithSuperResolutionJobRequest {
	s.Prompt = &v
	return s
}

func (s *SubmitAiGenerationWithSuperResolutionJobRequest) SetResolution(v string) *SubmitAiGenerationWithSuperResolutionJobRequest {
	s.Resolution = &v
	return s
}

func (s *SubmitAiGenerationWithSuperResolutionJobRequest) SetSuperResolution(v *SubmitAiGenerationWithSuperResolutionJobRequestSuperResolution) *SubmitAiGenerationWithSuperResolutionJobRequest {
	s.SuperResolution = v
	return s
}

func (s *SubmitAiGenerationWithSuperResolutionJobRequest) Validate() error {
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
	if s.SuperResolution != nil {
		if err := s.SuperResolution.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type SubmitAiGenerationWithSuperResolutionJobRequestInputAssets struct {
	// The serial number of the material, which must be a non-negative integer. Serial numbers under the same Slot cannot be duplicated.
	//
	// This parameter is required.
	//
	// example:
	//
	// 0
	Index *int32 `json:"Index,omitempty" xml:"Index,omitempty"`
	// The ID of the registered and accessible material. Pass the media asset ID. Do not use a URL instead.
	//
	// This parameter is required.
	//
	// example:
	//
	// d4eb4610c6f271f1a20de6e6c4586301
	MediaId *string `json:"MediaId,omitempty" xml:"MediaId,omitempty"`
	// The purpose of the material. Use first_frame and last_frame for the first and last frames, respectively. Use reference_image, reference_video, and reference_audio for reference images, videos, and audio, respectively.
	//
	// This parameter is required.
	//
	// example:
	//
	// first_frame
	Slot *string `json:"Slot,omitempty" xml:"Slot,omitempty"`
	// The upload record ID. If specified, it must correspond to the MediaId of this item.
	//
	// example:
	//
	// upl_ed0a64b584be4f97911a252435e4f3aa
	UploadRecordId *string `json:"UploadRecordId,omitempty" xml:"UploadRecordId,omitempty"`
}

func (s SubmitAiGenerationWithSuperResolutionJobRequestInputAssets) String() string {
	return dara.Prettify(s)
}

func (s SubmitAiGenerationWithSuperResolutionJobRequestInputAssets) GoString() string {
	return s.String()
}

func (s *SubmitAiGenerationWithSuperResolutionJobRequestInputAssets) GetIndex() *int32 {
	return s.Index
}

func (s *SubmitAiGenerationWithSuperResolutionJobRequestInputAssets) GetMediaId() *string {
	return s.MediaId
}

func (s *SubmitAiGenerationWithSuperResolutionJobRequestInputAssets) GetSlot() *string {
	return s.Slot
}

func (s *SubmitAiGenerationWithSuperResolutionJobRequestInputAssets) GetUploadRecordId() *string {
	return s.UploadRecordId
}

func (s *SubmitAiGenerationWithSuperResolutionJobRequestInputAssets) SetIndex(v int32) *SubmitAiGenerationWithSuperResolutionJobRequestInputAssets {
	s.Index = &v
	return s
}

func (s *SubmitAiGenerationWithSuperResolutionJobRequestInputAssets) SetMediaId(v string) *SubmitAiGenerationWithSuperResolutionJobRequestInputAssets {
	s.MediaId = &v
	return s
}

func (s *SubmitAiGenerationWithSuperResolutionJobRequestInputAssets) SetSlot(v string) *SubmitAiGenerationWithSuperResolutionJobRequestInputAssets {
	s.Slot = &v
	return s
}

func (s *SubmitAiGenerationWithSuperResolutionJobRequestInputAssets) SetUploadRecordId(v string) *SubmitAiGenerationWithSuperResolutionJobRequestInputAssets {
	s.UploadRecordId = &v
	return s
}

func (s *SubmitAiGenerationWithSuperResolutionJobRequestInputAssets) Validate() error {
	return dara.Validate(s)
}

type SubmitAiGenerationWithSuperResolutionJobRequestJobParams struct {
	// Specifies whether to generate audio.
	//
	// example:
	//
	// true
	EnableAudio *bool `json:"EnableAudio,omitempty" xml:"EnableAudio,omitempty"`
	// Specifies whether to automatically expand the prompt. This parameter applies only to the Wan 3.0 series and is enabled by default.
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
	// Specifies whether to add the watermark of the generation model. This setting does not change the watermark rules of the platform.
	//
	// example:
	//
	// false
	Watermark *bool `json:"Watermark,omitempty" xml:"Watermark,omitempty"`
}

func (s SubmitAiGenerationWithSuperResolutionJobRequestJobParams) String() string {
	return dara.Prettify(s)
}

func (s SubmitAiGenerationWithSuperResolutionJobRequestJobParams) GoString() string {
	return s.String()
}

func (s *SubmitAiGenerationWithSuperResolutionJobRequestJobParams) GetEnableAudio() *bool {
	return s.EnableAudio
}

func (s *SubmitAiGenerationWithSuperResolutionJobRequestJobParams) GetPromptExtend() *bool {
	return s.PromptExtend
}

func (s *SubmitAiGenerationWithSuperResolutionJobRequestJobParams) GetSeed() *int64 {
	return s.Seed
}

func (s *SubmitAiGenerationWithSuperResolutionJobRequestJobParams) GetWatermark() *bool {
	return s.Watermark
}

func (s *SubmitAiGenerationWithSuperResolutionJobRequestJobParams) SetEnableAudio(v bool) *SubmitAiGenerationWithSuperResolutionJobRequestJobParams {
	s.EnableAudio = &v
	return s
}

func (s *SubmitAiGenerationWithSuperResolutionJobRequestJobParams) SetPromptExtend(v bool) *SubmitAiGenerationWithSuperResolutionJobRequestJobParams {
	s.PromptExtend = &v
	return s
}

func (s *SubmitAiGenerationWithSuperResolutionJobRequestJobParams) SetSeed(v int64) *SubmitAiGenerationWithSuperResolutionJobRequestJobParams {
	s.Seed = &v
	return s
}

func (s *SubmitAiGenerationWithSuperResolutionJobRequestJobParams) SetWatermark(v bool) *SubmitAiGenerationWithSuperResolutionJobRequestJobParams {
	s.Watermark = &v
	return s
}

func (s *SubmitAiGenerationWithSuperResolutionJobRequestJobParams) Validate() error {
	return dara.Validate(s)
}

type SubmitAiGenerationWithSuperResolutionJobRequestSuperResolution struct {
	// The super-resolution algorithm. A value of standard indicates the standard algorithm, and pro indicates the professional enhancement algorithm. Default value: pro.
	//
	// example:
	//
	// pro
	AlgoType *string `json:"AlgoType,omitempty" xml:"AlgoType,omitempty"`
	// The enhancement strength. This parameter is optional only when AlgoType is set to pro. Valid values: low, mid, and high. Default value: mid. Omit this parameter when standard is used.
	//
	// example:
	//
	// mid
	Strength *string `json:"Strength,omitempty" xml:"Strength,omitempty"`
	// The number of pixels for the short side of the final video. This parameter is required. Valid values: 720, 1080, 1440, 2160, and 4320. For example, pass 2160 for a 16:9 4K video.
	//
	// This parameter is required.
	//
	// example:
	//
	// 2160
	TargetResolution *int32 `json:"TargetResolution,omitempty" xml:"TargetResolution,omitempty"`
}

func (s SubmitAiGenerationWithSuperResolutionJobRequestSuperResolution) String() string {
	return dara.Prettify(s)
}

func (s SubmitAiGenerationWithSuperResolutionJobRequestSuperResolution) GoString() string {
	return s.String()
}

func (s *SubmitAiGenerationWithSuperResolutionJobRequestSuperResolution) GetAlgoType() *string {
	return s.AlgoType
}

func (s *SubmitAiGenerationWithSuperResolutionJobRequestSuperResolution) GetStrength() *string {
	return s.Strength
}

func (s *SubmitAiGenerationWithSuperResolutionJobRequestSuperResolution) GetTargetResolution() *int32 {
	return s.TargetResolution
}

func (s *SubmitAiGenerationWithSuperResolutionJobRequestSuperResolution) SetAlgoType(v string) *SubmitAiGenerationWithSuperResolutionJobRequestSuperResolution {
	s.AlgoType = &v
	return s
}

func (s *SubmitAiGenerationWithSuperResolutionJobRequestSuperResolution) SetStrength(v string) *SubmitAiGenerationWithSuperResolutionJobRequestSuperResolution {
	s.Strength = &v
	return s
}

func (s *SubmitAiGenerationWithSuperResolutionJobRequestSuperResolution) SetTargetResolution(v int32) *SubmitAiGenerationWithSuperResolutionJobRequestSuperResolution {
	s.TargetResolution = &v
	return s
}

func (s *SubmitAiGenerationWithSuperResolutionJobRequestSuperResolution) Validate() error {
	return dara.Validate(s)
}
