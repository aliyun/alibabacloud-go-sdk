// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateVideoTaskRequest interface {
	dara.Model
	String() string
	GoString() string
	SetInput(v *CreateVideoTaskRequestInput) *CreateVideoTaskRequest
	GetInput() *CreateVideoTaskRequestInput
	SetModel(v string) *CreateVideoTaskRequest
	GetModel() *string
	SetParameters(v *CreateVideoTaskRequestParameters) *CreateVideoTaskRequest
	GetParameters() *CreateVideoTaskRequestParameters
}

type CreateVideoTaskRequest struct {
	// The input for video generation. You must provide at least one of the text prompt and the reference material, or provide both.
	//
	// This parameter is required.
	Input *CreateVideoTaskRequestInput `json:"input,omitempty" xml:"input,omitempty" type:"Struct"`
	// The identifier of the video generation model. Valid values: c_qwen_video, c_qwen_video_lite, and c_qwen_video_turbo. You must also specify parameters.resolution.
	//
	// This parameter is required.
	//
	// example:
	//
	// c_qwen_video
	Model *string `json:"model,omitempty" xml:"model,omitempty"`
	// The optional video generation parameters used to set the target duration and the resolution supported by the model.
	Parameters *CreateVideoTaskRequestParameters `json:"parameters,omitempty" xml:"parameters,omitempty" type:"Struct"`
}

func (s CreateVideoTaskRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateVideoTaskRequest) GoString() string {
	return s.String()
}

func (s *CreateVideoTaskRequest) GetInput() *CreateVideoTaskRequestInput {
	return s.Input
}

func (s *CreateVideoTaskRequest) GetModel() *string {
	return s.Model
}

func (s *CreateVideoTaskRequest) GetParameters() *CreateVideoTaskRequestParameters {
	return s.Parameters
}

func (s *CreateVideoTaskRequest) SetInput(v *CreateVideoTaskRequestInput) *CreateVideoTaskRequest {
	s.Input = v
	return s
}

func (s *CreateVideoTaskRequest) SetModel(v string) *CreateVideoTaskRequest {
	s.Model = &v
	return s
}

func (s *CreateVideoTaskRequest) SetParameters(v *CreateVideoTaskRequestParameters) *CreateVideoTaskRequest {
	s.Parameters = v
	return s
}

func (s *CreateVideoTaskRequest) Validate() error {
	if s.Input != nil {
		if err := s.Input.Validate(); err != nil {
			return err
		}
	}
	if s.Parameters != nil {
		if err := s.Parameters.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateVideoTaskRequestInput struct {
	// The list of reference materials. For each item, use type to specify the material purpose and url to specify the file address. This parameter can be omitted when only text generation is used.
	Media []*CreateVideoTaskRequestInputMedia `json:"media,omitempty" xml:"media,omitempty" type:"Repeated"`
	// The description of the desired scenes, actions, or shots to generate. The maximum length is 5,000 characters. This parameter is required when no reference material is provided.
	//
	// example:
	//
	// Showcase product appearance
	Prompt *string `json:"prompt,omitempty" xml:"prompt,omitempty"`
}

func (s CreateVideoTaskRequestInput) String() string {
	return dara.Prettify(s)
}

func (s CreateVideoTaskRequestInput) GoString() string {
	return s.String()
}

func (s *CreateVideoTaskRequestInput) GetMedia() []*CreateVideoTaskRequestInputMedia {
	return s.Media
}

func (s *CreateVideoTaskRequestInput) GetPrompt() *string {
	return s.Prompt
}

func (s *CreateVideoTaskRequestInput) SetMedia(v []*CreateVideoTaskRequestInputMedia) *CreateVideoTaskRequestInput {
	s.Media = v
	return s
}

func (s *CreateVideoTaskRequestInput) SetPrompt(v string) *CreateVideoTaskRequestInput {
	s.Prompt = &v
	return s
}

func (s *CreateVideoTaskRequestInput) Validate() error {
	if s.Media != nil {
		for _, item := range s.Media {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type CreateVideoTaskRequestInputMedia struct {
	// The purpose of the material. Valid values: first_frame for the first frame image, last_frame for the last frame image, reference_image for the reference image, reference_video for the reference video, and reference_audio for the reference audio.
	//
	// example:
	//
	// first_frame
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
	// The public HTTP or HTTPS URL of the reference material. The file content must match the material purpose specified by type.
	//
	// example:
	//
	// https://example.com/product.jpg
	Url *string `json:"url,omitempty" xml:"url,omitempty"`
}

func (s CreateVideoTaskRequestInputMedia) String() string {
	return dara.Prettify(s)
}

func (s CreateVideoTaskRequestInputMedia) GoString() string {
	return s.String()
}

func (s *CreateVideoTaskRequestInputMedia) GetType() *string {
	return s.Type
}

func (s *CreateVideoTaskRequestInputMedia) GetUrl() *string {
	return s.Url
}

func (s *CreateVideoTaskRequestInputMedia) SetType(v string) *CreateVideoTaskRequestInputMedia {
	s.Type = &v
	return s
}

func (s *CreateVideoTaskRequestInputMedia) SetUrl(v string) *CreateVideoTaskRequestInputMedia {
	s.Url = &v
	return s
}

func (s *CreateVideoTaskRequestInputMedia) Validate() error {
	return dara.Validate(s)
}

type CreateVideoTaskRequestParameters struct {
	// Specifies whether to add an AI watermark to the output video. Set this parameter to true to enable the feature, or set it to false or leave it empty to disable the feature. This feature can be enabled together with brandWatermark.
	//
	// example:
	//
	// true
	AiWatermark *bool `json:"aiWatermark,omitempty" xml:"aiWatermark,omitempty"`
	// Specifies whether to generate audio. Default value: true. A value of true indicates that audio is generated. A value of false indicates that audio is not generated.
	//
	// example:
	//
	// true
	Audio *bool `json:"audio,omitempty" xml:"audio,omitempty"`
	// Specifies whether to add a brand watermark to the output video. Set this parameter to true to enable the feature, or set it to false or leave it empty to disable the feature. This feature can be enabled together with aiWatermark.
	//
	// example:
	//
	// true
	BrandWatermark *bool `json:"brandWatermark,omitempty" xml:"brandWatermark,omitempty"`
	// The target video duration in seconds. Default value: 5. You can specify an integer from 2 to 30, or specify -1 to let the model determine the duration.
	//
	// example:
	//
	// 5
	Duration *int32 `json:"duration,omitempty" xml:"duration,omitempty"`
	// The video output format. Valid values: mp4 and mov. This parameter is supported only by c_qwen_video_1.0 and c_qwen_video_turbo_1.0.
	//
	// example:
	//
	// mp4
	OutputFormat *string `json:"outputFormat,omitempty" xml:"outputFormat,omitempty"`
	// The video aspect ratio. Valid values: adaptive, 16:9, 9:16, 4:3, 3:4, and 1:1. c_qwen_video_1.0 and c_qwen_video_turbo_1.0 also support 21:9.
	//
	// example:
	//
	// 16:9
	Ratio *string `json:"ratio,omitempty" xml:"ratio,omitempty"`
	// The reference task type. Valid values: auto (default), reference (reference generation), edit (editing), and extend (extension). This parameter is supported only by c_qwen_video_1.0 and c_qwen_video_turbo_1.0.
	//
	// example:
	//
	// auto
	ReferenceTaskType *string `json:"referenceTaskType,omitempty" xml:"referenceTaskType,omitempty"`
	// The target video resolution. This parameter is required by the server. c_qwen_video and c_qwen_video_turbo support 480P, 720P, and 1080P. c_qwen_video_lite supports 720P and 1080P.
	//
	// example:
	//
	// 720P
	Resolution *string `json:"resolution,omitempty" xml:"resolution,omitempty"`
	// Specifies whether to return the last frame image. Default value: false. This parameter is supported only by c_qwen_video_1.0 and c_qwen_video_turbo_1.0.
	//
	// example:
	//
	// true
	ReturnLastFrame *bool `json:"returnLastFrame,omitempty" xml:"returnLastFrame,omitempty"`
	// The random seed. Valid values: integers from 0 to 2147483647.
	//
	// example:
	//
	// 42
	Seed *int32 `json:"seed,omitempty" xml:"seed,omitempty"`
}

func (s CreateVideoTaskRequestParameters) String() string {
	return dara.Prettify(s)
}

func (s CreateVideoTaskRequestParameters) GoString() string {
	return s.String()
}

func (s *CreateVideoTaskRequestParameters) GetAiWatermark() *bool {
	return s.AiWatermark
}

func (s *CreateVideoTaskRequestParameters) GetAudio() *bool {
	return s.Audio
}

func (s *CreateVideoTaskRequestParameters) GetBrandWatermark() *bool {
	return s.BrandWatermark
}

func (s *CreateVideoTaskRequestParameters) GetDuration() *int32 {
	return s.Duration
}

func (s *CreateVideoTaskRequestParameters) GetOutputFormat() *string {
	return s.OutputFormat
}

func (s *CreateVideoTaskRequestParameters) GetRatio() *string {
	return s.Ratio
}

func (s *CreateVideoTaskRequestParameters) GetReferenceTaskType() *string {
	return s.ReferenceTaskType
}

func (s *CreateVideoTaskRequestParameters) GetResolution() *string {
	return s.Resolution
}

func (s *CreateVideoTaskRequestParameters) GetReturnLastFrame() *bool {
	return s.ReturnLastFrame
}

func (s *CreateVideoTaskRequestParameters) GetSeed() *int32 {
	return s.Seed
}

func (s *CreateVideoTaskRequestParameters) SetAiWatermark(v bool) *CreateVideoTaskRequestParameters {
	s.AiWatermark = &v
	return s
}

func (s *CreateVideoTaskRequestParameters) SetAudio(v bool) *CreateVideoTaskRequestParameters {
	s.Audio = &v
	return s
}

func (s *CreateVideoTaskRequestParameters) SetBrandWatermark(v bool) *CreateVideoTaskRequestParameters {
	s.BrandWatermark = &v
	return s
}

func (s *CreateVideoTaskRequestParameters) SetDuration(v int32) *CreateVideoTaskRequestParameters {
	s.Duration = &v
	return s
}

func (s *CreateVideoTaskRequestParameters) SetOutputFormat(v string) *CreateVideoTaskRequestParameters {
	s.OutputFormat = &v
	return s
}

func (s *CreateVideoTaskRequestParameters) SetRatio(v string) *CreateVideoTaskRequestParameters {
	s.Ratio = &v
	return s
}

func (s *CreateVideoTaskRequestParameters) SetReferenceTaskType(v string) *CreateVideoTaskRequestParameters {
	s.ReferenceTaskType = &v
	return s
}

func (s *CreateVideoTaskRequestParameters) SetResolution(v string) *CreateVideoTaskRequestParameters {
	s.Resolution = &v
	return s
}

func (s *CreateVideoTaskRequestParameters) SetReturnLastFrame(v bool) *CreateVideoTaskRequestParameters {
	s.ReturnLastFrame = &v
	return s
}

func (s *CreateVideoTaskRequestParameters) SetSeed(v int32) *CreateVideoTaskRequestParameters {
	s.Seed = &v
	return s
}

func (s *CreateVideoTaskRequestParameters) Validate() error {
	return dara.Validate(s)
}
