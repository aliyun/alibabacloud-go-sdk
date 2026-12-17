// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSubmitAiGenerationWithSuperResolutionJobShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAspectRatio(v string) *SubmitAiGenerationWithSuperResolutionJobShrinkRequest
	GetAspectRatio() *string
	SetClientToken(v string) *SubmitAiGenerationWithSuperResolutionJobShrinkRequest
	GetClientToken() *string
	SetDuration(v int32) *SubmitAiGenerationWithSuperResolutionJobShrinkRequest
	GetDuration() *int32
	SetInputAssetsShrink(v string) *SubmitAiGenerationWithSuperResolutionJobShrinkRequest
	GetInputAssetsShrink() *string
	SetJobParamsShrink(v string) *SubmitAiGenerationWithSuperResolutionJobShrinkRequest
	GetJobParamsShrink() *string
	SetJobType(v string) *SubmitAiGenerationWithSuperResolutionJobShrinkRequest
	GetJobType() *string
	SetModel(v string) *SubmitAiGenerationWithSuperResolutionJobShrinkRequest
	GetModel() *string
	SetPrompt(v string) *SubmitAiGenerationWithSuperResolutionJobShrinkRequest
	GetPrompt() *string
	SetResolution(v string) *SubmitAiGenerationWithSuperResolutionJobShrinkRequest
	GetResolution() *string
	SetSuperResolutionShrink(v string) *SubmitAiGenerationWithSuperResolutionJobShrinkRequest
	GetSuperResolutionShrink() *string
}

type SubmitAiGenerationWithSuperResolutionJobShrinkRequest struct {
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
	InputAssetsShrink *string `json:"InputAssets,omitempty" xml:"InputAssets,omitempty"`
	// The generation parameters for the original video. The HappyWan series supports EnableAudio and Watermark. The Wan 3.0 series also supports Seed and PromptExtend.
	JobParamsShrink *string `json:"JobParams,omitempty" xml:"JobParams,omitempty"`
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
	SuperResolutionShrink *string `json:"SuperResolution,omitempty" xml:"SuperResolution,omitempty"`
}

func (s SubmitAiGenerationWithSuperResolutionJobShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s SubmitAiGenerationWithSuperResolutionJobShrinkRequest) GoString() string {
	return s.String()
}

func (s *SubmitAiGenerationWithSuperResolutionJobShrinkRequest) GetAspectRatio() *string {
	return s.AspectRatio
}

func (s *SubmitAiGenerationWithSuperResolutionJobShrinkRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *SubmitAiGenerationWithSuperResolutionJobShrinkRequest) GetDuration() *int32 {
	return s.Duration
}

func (s *SubmitAiGenerationWithSuperResolutionJobShrinkRequest) GetInputAssetsShrink() *string {
	return s.InputAssetsShrink
}

func (s *SubmitAiGenerationWithSuperResolutionJobShrinkRequest) GetJobParamsShrink() *string {
	return s.JobParamsShrink
}

func (s *SubmitAiGenerationWithSuperResolutionJobShrinkRequest) GetJobType() *string {
	return s.JobType
}

func (s *SubmitAiGenerationWithSuperResolutionJobShrinkRequest) GetModel() *string {
	return s.Model
}

func (s *SubmitAiGenerationWithSuperResolutionJobShrinkRequest) GetPrompt() *string {
	return s.Prompt
}

func (s *SubmitAiGenerationWithSuperResolutionJobShrinkRequest) GetResolution() *string {
	return s.Resolution
}

func (s *SubmitAiGenerationWithSuperResolutionJobShrinkRequest) GetSuperResolutionShrink() *string {
	return s.SuperResolutionShrink
}

func (s *SubmitAiGenerationWithSuperResolutionJobShrinkRequest) SetAspectRatio(v string) *SubmitAiGenerationWithSuperResolutionJobShrinkRequest {
	s.AspectRatio = &v
	return s
}

func (s *SubmitAiGenerationWithSuperResolutionJobShrinkRequest) SetClientToken(v string) *SubmitAiGenerationWithSuperResolutionJobShrinkRequest {
	s.ClientToken = &v
	return s
}

func (s *SubmitAiGenerationWithSuperResolutionJobShrinkRequest) SetDuration(v int32) *SubmitAiGenerationWithSuperResolutionJobShrinkRequest {
	s.Duration = &v
	return s
}

func (s *SubmitAiGenerationWithSuperResolutionJobShrinkRequest) SetInputAssetsShrink(v string) *SubmitAiGenerationWithSuperResolutionJobShrinkRequest {
	s.InputAssetsShrink = &v
	return s
}

func (s *SubmitAiGenerationWithSuperResolutionJobShrinkRequest) SetJobParamsShrink(v string) *SubmitAiGenerationWithSuperResolutionJobShrinkRequest {
	s.JobParamsShrink = &v
	return s
}

func (s *SubmitAiGenerationWithSuperResolutionJobShrinkRequest) SetJobType(v string) *SubmitAiGenerationWithSuperResolutionJobShrinkRequest {
	s.JobType = &v
	return s
}

func (s *SubmitAiGenerationWithSuperResolutionJobShrinkRequest) SetModel(v string) *SubmitAiGenerationWithSuperResolutionJobShrinkRequest {
	s.Model = &v
	return s
}

func (s *SubmitAiGenerationWithSuperResolutionJobShrinkRequest) SetPrompt(v string) *SubmitAiGenerationWithSuperResolutionJobShrinkRequest {
	s.Prompt = &v
	return s
}

func (s *SubmitAiGenerationWithSuperResolutionJobShrinkRequest) SetResolution(v string) *SubmitAiGenerationWithSuperResolutionJobShrinkRequest {
	s.Resolution = &v
	return s
}

func (s *SubmitAiGenerationWithSuperResolutionJobShrinkRequest) SetSuperResolutionShrink(v string) *SubmitAiGenerationWithSuperResolutionJobShrinkRequest {
	s.SuperResolutionShrink = &v
	return s
}

func (s *SubmitAiGenerationWithSuperResolutionJobShrinkRequest) Validate() error {
	return dara.Validate(s)
}
