// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGeneralImageGenerationShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetJobType(v string) *GeneralImageGenerationShrinkRequest
	GetJobType() *string
	SetMode(v string) *GeneralImageGenerationShrinkRequest
	GetMode() *string
	SetN(v int32) *GeneralImageGenerationShrinkRequest
	GetN() *int32
	SetOperation(v string) *GeneralImageGenerationShrinkRequest
	GetOperation() *string
	SetPrompt(v string) *GeneralImageGenerationShrinkRequest
	GetPrompt() *string
	SetPromptExtend(v bool) *GeneralImageGenerationShrinkRequest
	GetPromptExtend() *bool
	SetRatio(v string) *GeneralImageGenerationShrinkRequest
	GetRatio() *string
	SetReferenceUrlShrink(v string) *GeneralImageGenerationShrinkRequest
	GetReferenceUrlShrink() *string
	SetResolution(v string) *GeneralImageGenerationShrinkRequest
	GetResolution() *string
	SetScene(v string) *GeneralImageGenerationShrinkRequest
	GetScene() *string
	SetWatermark(v bool) *GeneralImageGenerationShrinkRequest
	GetWatermark() *bool
}

type GeneralImageGenerationShrinkRequest struct {
	// The task type. Select the generation method. Valid values:
	//
	// - text_to_image: Generates an image using only text descriptions.
	//
	// - image_to_image: Generates or edits an image based on an existing image.
	//
	// This parameter is required.
	//
	// example:
	//
	// text_to_image
	JobType *string `json:"JobType,omitempty" xml:"JobType,omitempty"`
	// The generation mode. The lite mode is faster and more cost-effective. The plus mode produces finer image effects and supports more reference images.
	//
	// This parameter is required.
	//
	// example:
	//
	// lite
	Mode *string `json:"Mode,omitempty" xml:"Mode,omitempty"`
	// The number of images generated per call. Valid values: 1 to 4. Default value: 1.
	//
	// example:
	//
	// 1
	N *int32 `json:"N,omitempty" xml:"N,omitempty"`
	// The specific operation for image generation or editing. Only one operation can be selected. Valid values:
	//
	// - For the general scenario:
	//
	//   - general_generate: General generation.
	//
	//   - outpaint: AI outpainting.
	//
	// - For the product_ecommerce scenario:
	//
	//   - scene_generate: Scene image generation.
	//
	//   - product_replace: Product replacement.
	//
	// - For the cloth_ecommerce scenario:
	//
	//   - model_generate: Model image generation.
	//
	// - For both the product_ecommerce and cloth_ecommerce scenarios:
	//
	//   - detail_generate: Detail image generation.
	//
	//   - selling_point_generate: Selling point image generation.
	//
	//   - scene_variation: Scene variation.
	//
	//   - subject_extract: Subject extraction.
	//
	//   - recolor: Recolor.
	//
	// This parameter is required.
	//
	// example:
	//
	// generate_generate
	Operation *string `json:"Operation,omitempty" xml:"Operation,omitempty"`
	// The content of the image you want to generate. Enter only one prompt, up to 5,000 characters in length.
	//
	// This parameter is required.
	//
	// example:
	//
	// A white ceramic cup placed in a simple studio background
	Prompt *string `json:"Prompt,omitempty" xml:"Prompt,omitempty"`
	// Specifies whether automatic optimization is enabled for the entered prompt. When enabled, image details are completed to make the generation effect closer to the description. Default value: true.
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
	// The URLs of the reference images. Enter publicly accessible URLs.
	//
	// This parameter is used only when generating images from images. It is not supported for generating images from text.
	//
	// The number of images that can be uploaded varies by mode: up to 3 images in lite mode, and up to 9 images in plus mode.
	//
	// example:
	//
	// ["https://example.com/referece.jpg"]
	ReferenceUrlShrink *string `json:"ReferenceUrl,omitempty" xml:"ReferenceUrl,omitempty"`
	// The resolution of the output image. Valid values: 1K and 2K. Default value: 1K.
	//
	// example:
	//
	// 1K
	Resolution *string `json:"Resolution,omitempty" xml:"Resolution,omitempty"`
	// The scenario. Valid values:
	//
	// - general: General scenario.
	//
	// - product_ecommerce: General product scenario.
	//
	// - cloth_ecommerce: Apparel and accessories scenario.
	//
	// Only one scenario can be selected.
	//
	// - If the task type is text_to_image, only general is supported.
	//
	// - If the task type is image_to_image, general, product_ecommerce, and cloth_ecommerce are supported.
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

func (s GeneralImageGenerationShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s GeneralImageGenerationShrinkRequest) GoString() string {
	return s.String()
}

func (s *GeneralImageGenerationShrinkRequest) GetJobType() *string {
	return s.JobType
}

func (s *GeneralImageGenerationShrinkRequest) GetMode() *string {
	return s.Mode
}

func (s *GeneralImageGenerationShrinkRequest) GetN() *int32 {
	return s.N
}

func (s *GeneralImageGenerationShrinkRequest) GetOperation() *string {
	return s.Operation
}

func (s *GeneralImageGenerationShrinkRequest) GetPrompt() *string {
	return s.Prompt
}

func (s *GeneralImageGenerationShrinkRequest) GetPromptExtend() *bool {
	return s.PromptExtend
}

func (s *GeneralImageGenerationShrinkRequest) GetRatio() *string {
	return s.Ratio
}

func (s *GeneralImageGenerationShrinkRequest) GetReferenceUrlShrink() *string {
	return s.ReferenceUrlShrink
}

func (s *GeneralImageGenerationShrinkRequest) GetResolution() *string {
	return s.Resolution
}

func (s *GeneralImageGenerationShrinkRequest) GetScene() *string {
	return s.Scene
}

func (s *GeneralImageGenerationShrinkRequest) GetWatermark() *bool {
	return s.Watermark
}

func (s *GeneralImageGenerationShrinkRequest) SetJobType(v string) *GeneralImageGenerationShrinkRequest {
	s.JobType = &v
	return s
}

func (s *GeneralImageGenerationShrinkRequest) SetMode(v string) *GeneralImageGenerationShrinkRequest {
	s.Mode = &v
	return s
}

func (s *GeneralImageGenerationShrinkRequest) SetN(v int32) *GeneralImageGenerationShrinkRequest {
	s.N = &v
	return s
}

func (s *GeneralImageGenerationShrinkRequest) SetOperation(v string) *GeneralImageGenerationShrinkRequest {
	s.Operation = &v
	return s
}

func (s *GeneralImageGenerationShrinkRequest) SetPrompt(v string) *GeneralImageGenerationShrinkRequest {
	s.Prompt = &v
	return s
}

func (s *GeneralImageGenerationShrinkRequest) SetPromptExtend(v bool) *GeneralImageGenerationShrinkRequest {
	s.PromptExtend = &v
	return s
}

func (s *GeneralImageGenerationShrinkRequest) SetRatio(v string) *GeneralImageGenerationShrinkRequest {
	s.Ratio = &v
	return s
}

func (s *GeneralImageGenerationShrinkRequest) SetReferenceUrlShrink(v string) *GeneralImageGenerationShrinkRequest {
	s.ReferenceUrlShrink = &v
	return s
}

func (s *GeneralImageGenerationShrinkRequest) SetResolution(v string) *GeneralImageGenerationShrinkRequest {
	s.Resolution = &v
	return s
}

func (s *GeneralImageGenerationShrinkRequest) SetScene(v string) *GeneralImageGenerationShrinkRequest {
	s.Scene = &v
	return s
}

func (s *GeneralImageGenerationShrinkRequest) SetWatermark(v bool) *GeneralImageGenerationShrinkRequest {
	s.Watermark = &v
	return s
}

func (s *GeneralImageGenerationShrinkRequest) Validate() error {
	return dara.Validate(s)
}
