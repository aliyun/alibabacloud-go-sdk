// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGeneralImageGenerationRequest interface {
	dara.Model
	String() string
	GoString() string
	SetJobType(v string) *GeneralImageGenerationRequest
	GetJobType() *string
	SetMode(v string) *GeneralImageGenerationRequest
	GetMode() *string
	SetN(v int32) *GeneralImageGenerationRequest
	GetN() *int32
	SetOperation(v string) *GeneralImageGenerationRequest
	GetOperation() *string
	SetPrompt(v string) *GeneralImageGenerationRequest
	GetPrompt() *string
	SetPromptExtend(v bool) *GeneralImageGenerationRequest
	GetPromptExtend() *bool
	SetRatio(v string) *GeneralImageGenerationRequest
	GetRatio() *string
	SetReferenceUrl(v []*string) *GeneralImageGenerationRequest
	GetReferenceUrl() []*string
	SetResolution(v string) *GeneralImageGenerationRequest
	GetResolution() *string
	SetScene(v string) *GeneralImageGenerationRequest
	GetScene() *string
	SetWatermark(v bool) *GeneralImageGenerationRequest
	GetWatermark() *bool
}

type GeneralImageGenerationRequest struct {
	// The task type. Select the generation method.
	//
	// text_to_image: Generate images using only text descriptions.
	//
	// image_to_image: Generate or edit images based on existing images.
	//
	// This parameter is required.
	//
	// example:
	//
	// text_to_image
	JobType *string `json:"JobType,omitempty" xml:"JobType,omitempty"`
	// The generation mode. The lite mode is faster and more cost-effective. The plus mode provides finer image effects and supports more reference images.
	//
	// This parameter is required.
	//
	// example:
	//
	// lite
	Mode *string `json:"Mode,omitempty" xml:"Mode,omitempty"`
	// The number of images generated per request. Valid values: 1 to 4. Default value: 1.
	//
	// example:
	//
	// 1
	N *int32 `json:"N,omitempty" xml:"N,omitempty"`
	// The specific operation for image generation or editing. Only one operation can be selected. Valid values:
	//
	// [general] scenario
	//
	// 	- general_generate (General generation)
	//
	//
	//
	// 	- outpaint (AI outpainting)
	//
	//
	//
	// [product_ecommerce] scenario
	//
	//
	//
	// 	- scene_generate (Scene image generation)
	//
	//
	//
	// 	- product_replace (Product replacement)
	//
	//
	//
	// [cloth_ecommerce] scenario
	//
	//
	//
	// 	- model_generate (Model image generation)
	//
	//
	//
	// [product_ecommerce] and [cloth_ecommerce] scenarios
	//
	//
	//
	// 	- detail_generate (Detail image generation)
	//
	//
	//
	// 	- selling_point_generate (Selling point image generation)
	//
	//
	//
	// 	- scene_variation (Scene variation)
	//
	//
	//
	// 	- subject_extract (Subject extraction)
	//
	//
	//
	// 	- recolor (Recolor)
	//
	// This parameter is required.
	//
	// example:
	//
	// generate_generate
	Operation *string `json:"Operation,omitempty" xml:"Operation,omitempty"`
	// The content of the image you want to generate. Enter only one prompt, up to 5,000 characters.
	//
	// This parameter is required.
	//
	// example:
	//
	// A white ceramic cup placed in a simple studio background
	Prompt *string `json:"Prompt,omitempty" xml:"Prompt,omitempty"`
	// Specifies whether automatic optimization is applied to the entered prompt. When enabled, image details are completed to make the generated effect closer to the description. Default value: true.
	//
	// example:
	//
	// true
	PromptExtend *bool `json:"PromptExtend,omitempty" xml:"PromptExtend,omitempty"`
	// The aspect ratio of the image. Valid values: 1:1, 2:3, 3:2, 4:3, 3:4, 16:9, and 9:16. Default value: 1:1.
	//
	// example:
	//
	// 1:1
	Ratio *string `json:"Ratio,omitempty" xml:"Ratio,omitempty"`
	// The URLs of the reference images. Enter publicly accessible links.
	//
	// Used only for image-to-image generation. Not supported for text-to-image generation.
	//
	// The number of images that can be uploaded varies by mode: up to 3 images in lite mode and up to 9 images in plus mode.
	//
	// example:
	//
	// ["https://example.com/referece.jpg"]
	ReferenceUrl []*string `json:"ReferenceUrl,omitempty" xml:"ReferenceUrl,omitempty" type:"Repeated"`
	// The resolution of the output image. Valid values: 1K and 2K. Default value: 1K.
	//
	// example:
	//
	// 1K
	Resolution *string `json:"Resolution,omitempty" xml:"Resolution,omitempty"`
	// The scenario. Scenarios are divided into general (general scenario), product_ecommerce (general product scenario), and cloth_ecommerce (apparel and accessories scenario). Only one scenario can be selected.
	//
	// 	- If the task type is text_to_image, only general is supported.
	//
	//
	//
	// 	- If the task type is image_to_image, general, product_ecommerce, and cloth_ecommerce are supported.
	//
	// This parameter is required.
	//
	// example:
	//
	// general
	Scene *string `json:"Scene,omitempty" xml:"Scene,omitempty"`
	// Specifies whether to add a watermark to the generated image. Default value: false.
	//
	// example:
	//
	// false
	Watermark *bool `json:"Watermark,omitempty" xml:"Watermark,omitempty"`
}

func (s GeneralImageGenerationRequest) String() string {
	return dara.Prettify(s)
}

func (s GeneralImageGenerationRequest) GoString() string {
	return s.String()
}

func (s *GeneralImageGenerationRequest) GetJobType() *string {
	return s.JobType
}

func (s *GeneralImageGenerationRequest) GetMode() *string {
	return s.Mode
}

func (s *GeneralImageGenerationRequest) GetN() *int32 {
	return s.N
}

func (s *GeneralImageGenerationRequest) GetOperation() *string {
	return s.Operation
}

func (s *GeneralImageGenerationRequest) GetPrompt() *string {
	return s.Prompt
}

func (s *GeneralImageGenerationRequest) GetPromptExtend() *bool {
	return s.PromptExtend
}

func (s *GeneralImageGenerationRequest) GetRatio() *string {
	return s.Ratio
}

func (s *GeneralImageGenerationRequest) GetReferenceUrl() []*string {
	return s.ReferenceUrl
}

func (s *GeneralImageGenerationRequest) GetResolution() *string {
	return s.Resolution
}

func (s *GeneralImageGenerationRequest) GetScene() *string {
	return s.Scene
}

func (s *GeneralImageGenerationRequest) GetWatermark() *bool {
	return s.Watermark
}

func (s *GeneralImageGenerationRequest) SetJobType(v string) *GeneralImageGenerationRequest {
	s.JobType = &v
	return s
}

func (s *GeneralImageGenerationRequest) SetMode(v string) *GeneralImageGenerationRequest {
	s.Mode = &v
	return s
}

func (s *GeneralImageGenerationRequest) SetN(v int32) *GeneralImageGenerationRequest {
	s.N = &v
	return s
}

func (s *GeneralImageGenerationRequest) SetOperation(v string) *GeneralImageGenerationRequest {
	s.Operation = &v
	return s
}

func (s *GeneralImageGenerationRequest) SetPrompt(v string) *GeneralImageGenerationRequest {
	s.Prompt = &v
	return s
}

func (s *GeneralImageGenerationRequest) SetPromptExtend(v bool) *GeneralImageGenerationRequest {
	s.PromptExtend = &v
	return s
}

func (s *GeneralImageGenerationRequest) SetRatio(v string) *GeneralImageGenerationRequest {
	s.Ratio = &v
	return s
}

func (s *GeneralImageGenerationRequest) SetReferenceUrl(v []*string) *GeneralImageGenerationRequest {
	s.ReferenceUrl = v
	return s
}

func (s *GeneralImageGenerationRequest) SetResolution(v string) *GeneralImageGenerationRequest {
	s.Resolution = &v
	return s
}

func (s *GeneralImageGenerationRequest) SetScene(v string) *GeneralImageGenerationRequest {
	s.Scene = &v
	return s
}

func (s *GeneralImageGenerationRequest) SetWatermark(v bool) *GeneralImageGenerationRequest {
	s.Watermark = &v
	return s
}

func (s *GeneralImageGenerationRequest) Validate() error {
	return dara.Validate(s)
}
