// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateViralReplicaTaskRequest interface {
	dara.Model
	String() string
	GoString() string
	SetInput(v *CreateViralReplicaTaskRequestInput) *CreateViralReplicaTaskRequest
	GetInput() *CreateViralReplicaTaskRequestInput
	SetParameters(v *CreateViralReplicaTaskRequestParameters) *CreateViralReplicaTaskRequest
	GetParameters() *CreateViralReplicaTaskRequestParameters
}

type CreateViralReplicaTaskRequest struct {
	// The input materials and customization requirements for the replication task. You must provide a main reference video and product images. You can also add character materials, brand logos, other reference images, and text descriptions.
	//
	// This parameter is required.
	Input *CreateViralReplicaTaskRequestInput `json:"input,omitempty" xml:"input,omitempty" type:"Struct"`
	// The output requirements for the replicated video. You must specify the resolution, aspect ratio, language, and subtitle toggle. You can also specify the target duration.
	//
	// This parameter is required.
	Parameters *CreateViralReplicaTaskRequestParameters `json:"parameters,omitempty" xml:"parameters,omitempty" type:"Struct"`
}

func (s CreateViralReplicaTaskRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateViralReplicaTaskRequest) GoString() string {
	return s.String()
}

func (s *CreateViralReplicaTaskRequest) GetInput() *CreateViralReplicaTaskRequestInput {
	return s.Input
}

func (s *CreateViralReplicaTaskRequest) GetParameters() *CreateViralReplicaTaskRequestParameters {
	return s.Parameters
}

func (s *CreateViralReplicaTaskRequest) SetInput(v *CreateViralReplicaTaskRequestInput) *CreateViralReplicaTaskRequest {
	s.Input = v
	return s
}

func (s *CreateViralReplicaTaskRequest) SetParameters(v *CreateViralReplicaTaskRequestParameters) *CreateViralReplicaTaskRequest {
	s.Parameters = v
	return s
}

func (s *CreateViralReplicaTaskRequest) Validate() error {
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

type CreateViralReplicaTaskRequestInput struct {
	// The optional brand logo image, provided through the url.
	LogoImage *CreateViralReplicaTaskRequestInputLogoImage `json:"logoImage,omitempty" xml:"logoImage,omitempty" type:"Struct"`
	// The optional other reference image, such as a scene image, provided through the url.
	OtherImage *CreateViralReplicaTaskRequestInputOtherImage `json:"otherImage,omitempty" xml:"otherImage,omitempty" type:"Struct"`
	// The list of product images to be displayed in the replicated video. This parameter is required. You can specify 1 to 5 images. For each item, provide the url of the image.
	//
	// This parameter is required.
	ProductImages []*CreateViralReplicaTaskRequestInputProductImages `json:"productImages,omitempty" xml:"productImages,omitempty" type:"Repeated"`
	// The supplementary requirements for the replicated video, such as the product features to be highlighted. This parameter is optional and can contain up to 1,000 characters.
	//
	// example:
	//
	// Showcase the provided product
	Prompt *string `json:"prompt,omitempty" xml:"prompt,omitempty"`
	// The optional list of character reference materials. You can specify up to 3 items in total, including at most 1 video. The remaining items can be images.
	RoleMaterials []*CreateViralReplicaTaskRequestInputRoleMaterials `json:"roleMaterials,omitempty" xml:"roleMaterials,omitempty" type:"Repeated"`
	// The public HTTP or HTTPS URL of the main reference video used to guide the replication. The duration must be greater than 0 and no more than 60 seconds. The file size must not exceed 200 MiB.
	//
	// This parameter is required.
	//
	// example:
	//
	// https://example.com/reference.mp4
	VideoUrl *string `json:"videoUrl,omitempty" xml:"videoUrl,omitempty"`
}

func (s CreateViralReplicaTaskRequestInput) String() string {
	return dara.Prettify(s)
}

func (s CreateViralReplicaTaskRequestInput) GoString() string {
	return s.String()
}

func (s *CreateViralReplicaTaskRequestInput) GetLogoImage() *CreateViralReplicaTaskRequestInputLogoImage {
	return s.LogoImage
}

func (s *CreateViralReplicaTaskRequestInput) GetOtherImage() *CreateViralReplicaTaskRequestInputOtherImage {
	return s.OtherImage
}

func (s *CreateViralReplicaTaskRequestInput) GetProductImages() []*CreateViralReplicaTaskRequestInputProductImages {
	return s.ProductImages
}

func (s *CreateViralReplicaTaskRequestInput) GetPrompt() *string {
	return s.Prompt
}

func (s *CreateViralReplicaTaskRequestInput) GetRoleMaterials() []*CreateViralReplicaTaskRequestInputRoleMaterials {
	return s.RoleMaterials
}

func (s *CreateViralReplicaTaskRequestInput) GetVideoUrl() *string {
	return s.VideoUrl
}

func (s *CreateViralReplicaTaskRequestInput) SetLogoImage(v *CreateViralReplicaTaskRequestInputLogoImage) *CreateViralReplicaTaskRequestInput {
	s.LogoImage = v
	return s
}

func (s *CreateViralReplicaTaskRequestInput) SetOtherImage(v *CreateViralReplicaTaskRequestInputOtherImage) *CreateViralReplicaTaskRequestInput {
	s.OtherImage = v
	return s
}

func (s *CreateViralReplicaTaskRequestInput) SetProductImages(v []*CreateViralReplicaTaskRequestInputProductImages) *CreateViralReplicaTaskRequestInput {
	s.ProductImages = v
	return s
}

func (s *CreateViralReplicaTaskRequestInput) SetPrompt(v string) *CreateViralReplicaTaskRequestInput {
	s.Prompt = &v
	return s
}

func (s *CreateViralReplicaTaskRequestInput) SetRoleMaterials(v []*CreateViralReplicaTaskRequestInputRoleMaterials) *CreateViralReplicaTaskRequestInput {
	s.RoleMaterials = v
	return s
}

func (s *CreateViralReplicaTaskRequestInput) SetVideoUrl(v string) *CreateViralReplicaTaskRequestInput {
	s.VideoUrl = &v
	return s
}

func (s *CreateViralReplicaTaskRequestInput) Validate() error {
	if s.LogoImage != nil {
		if err := s.LogoImage.Validate(); err != nil {
			return err
		}
	}
	if s.OtherImage != nil {
		if err := s.OtherImage.Validate(); err != nil {
			return err
		}
	}
	if s.ProductImages != nil {
		for _, item := range s.ProductImages {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.RoleMaterials != nil {
		for _, item := range s.RoleMaterials {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type CreateViralReplicaTaskRequestInputLogoImage struct {
	// The public HTTP or HTTPS URL of the brand logo image. The file size must not exceed 20 MiB.
	//
	// This parameter is required.
	//
	// example:
	//
	// https://example.com/logo.png
	Url *string `json:"url,omitempty" xml:"url,omitempty"`
}

func (s CreateViralReplicaTaskRequestInputLogoImage) String() string {
	return dara.Prettify(s)
}

func (s CreateViralReplicaTaskRequestInputLogoImage) GoString() string {
	return s.String()
}

func (s *CreateViralReplicaTaskRequestInputLogoImage) GetUrl() *string {
	return s.Url
}

func (s *CreateViralReplicaTaskRequestInputLogoImage) SetUrl(v string) *CreateViralReplicaTaskRequestInputLogoImage {
	s.Url = &v
	return s
}

func (s *CreateViralReplicaTaskRequestInputLogoImage) Validate() error {
	return dara.Validate(s)
}

type CreateViralReplicaTaskRequestInputOtherImage struct {
	// The public HTTP or HTTPS URL of the other reference image. The file size must not exceed 20 MiB.
	//
	// This parameter is required.
	//
	// example:
	//
	// https://example.com/scene.jpg
	Url *string `json:"url,omitempty" xml:"url,omitempty"`
}

func (s CreateViralReplicaTaskRequestInputOtherImage) String() string {
	return dara.Prettify(s)
}

func (s CreateViralReplicaTaskRequestInputOtherImage) GoString() string {
	return s.String()
}

func (s *CreateViralReplicaTaskRequestInputOtherImage) GetUrl() *string {
	return s.Url
}

func (s *CreateViralReplicaTaskRequestInputOtherImage) SetUrl(v string) *CreateViralReplicaTaskRequestInputOtherImage {
	s.Url = &v
	return s
}

func (s *CreateViralReplicaTaskRequestInputOtherImage) Validate() error {
	return dara.Validate(s)
}

type CreateViralReplicaTaskRequestInputProductImages struct {
	// The public HTTP or HTTPS URL of the product image. The size of a single image must not exceed 20 MiB.
	//
	// This parameter is required.
	//
	// example:
	//
	// https://example.com/product.jpg
	Url *string `json:"url,omitempty" xml:"url,omitempty"`
}

func (s CreateViralReplicaTaskRequestInputProductImages) String() string {
	return dara.Prettify(s)
}

func (s CreateViralReplicaTaskRequestInputProductImages) GoString() string {
	return s.String()
}

func (s *CreateViralReplicaTaskRequestInputProductImages) GetUrl() *string {
	return s.Url
}

func (s *CreateViralReplicaTaskRequestInputProductImages) SetUrl(v string) *CreateViralReplicaTaskRequestInputProductImages {
	s.Url = &v
	return s
}

func (s *CreateViralReplicaTaskRequestInputProductImages) Validate() error {
	return dara.Validate(s)
}

type CreateViralReplicaTaskRequestInputRoleMaterials struct {
	// The type of the character reference material. image indicates an image, and video indicates a video.
	//
	// This parameter is required.
	//
	// example:
	//
	// image
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
	// The public HTTP or HTTPS URL of the character reference material. The size of an image must not exceed 20 MiB. The size of a video must not exceed 200 MiB, and its duration must not exceed 15 seconds.
	//
	// This parameter is required.
	//
	// example:
	//
	// https://example.com/role.jpg
	Url *string `json:"url,omitempty" xml:"url,omitempty"`
}

func (s CreateViralReplicaTaskRequestInputRoleMaterials) String() string {
	return dara.Prettify(s)
}

func (s CreateViralReplicaTaskRequestInputRoleMaterials) GoString() string {
	return s.String()
}

func (s *CreateViralReplicaTaskRequestInputRoleMaterials) GetType() *string {
	return s.Type
}

func (s *CreateViralReplicaTaskRequestInputRoleMaterials) GetUrl() *string {
	return s.Url
}

func (s *CreateViralReplicaTaskRequestInputRoleMaterials) SetType(v string) *CreateViralReplicaTaskRequestInputRoleMaterials {
	s.Type = &v
	return s
}

func (s *CreateViralReplicaTaskRequestInputRoleMaterials) SetUrl(v string) *CreateViralReplicaTaskRequestInputRoleMaterials {
	s.Url = &v
	return s
}

func (s *CreateViralReplicaTaskRequestInputRoleMaterials) Validate() error {
	return dara.Validate(s)
}

type CreateViralReplicaTaskRequestParameters struct {
	// Specifies whether to add an AI watermark to the output video. Set to true to enable this feature, or set to false or omit this parameter to disable it. This feature can be enabled simultaneously with brandWatermark.
	//
	// example:
	//
	// true
	AiWatermark *bool `json:"aiWatermark,omitempty" xml:"aiWatermark,omitempty"`
	// Specifies whether to add a brand watermark to the output video. Set to true to enable this feature, or set to false or omit this parameter to disable it. This feature can be enabled simultaneously with aiWatermark.
	//
	// example:
	//
	// true
	BrandWatermark *bool `json:"brandWatermark,omitempty" xml:"brandWatermark,omitempty"`
	// The target video duration in seconds. Valid values: integers from 1 to 60. If this parameter is omitted, the duration of the main reference video is rounded up to the nearest whole second.
	//
	// example:
	//
	// 15
	Duration *int32 `json:"duration,omitempty" xml:"duration,omitempty"`
	// The language or dialect used in the replicated video. Valid values: zh-CN, yue, dongbei, chongqing, en, ja, ko, es, pt, id, taiwan, shaanxi, sichuan, shanghai, fr, and ar.
	//
	// This parameter is required.
	//
	// example:
	//
	// zh-CN
	Language *string `json:"language,omitempty" xml:"language,omitempty"`
	// The resolution of the output video. Valid values: 720P and 1080P.
	//
	// This parameter is required.
	//
	// example:
	//
	// 720P
	Resolution *string `json:"resolution,omitempty" xml:"resolution,omitempty"`
	// The aspect ratio of the output video. Valid values: 9:16, 16:9, 3:4, 4:3, and 1:1.
	//
	// This parameter is required.
	//
	// example:
	//
	// 9:16
	Size *string `json:"size,omitempty" xml:"size,omitempty"`
	// Specifies whether to generate subtitles. Pass a JSON boolean value. true indicates that subtitles are generated, and false indicates that subtitles are not generated.
	//
	// This parameter is required.
	//
	// example:
	//
	// true
	Subtitle *bool `json:"subtitle,omitempty" xml:"subtitle,omitempty"`
}

func (s CreateViralReplicaTaskRequestParameters) String() string {
	return dara.Prettify(s)
}

func (s CreateViralReplicaTaskRequestParameters) GoString() string {
	return s.String()
}

func (s *CreateViralReplicaTaskRequestParameters) GetAiWatermark() *bool {
	return s.AiWatermark
}

func (s *CreateViralReplicaTaskRequestParameters) GetBrandWatermark() *bool {
	return s.BrandWatermark
}

func (s *CreateViralReplicaTaskRequestParameters) GetDuration() *int32 {
	return s.Duration
}

func (s *CreateViralReplicaTaskRequestParameters) GetLanguage() *string {
	return s.Language
}

func (s *CreateViralReplicaTaskRequestParameters) GetResolution() *string {
	return s.Resolution
}

func (s *CreateViralReplicaTaskRequestParameters) GetSize() *string {
	return s.Size
}

func (s *CreateViralReplicaTaskRequestParameters) GetSubtitle() *bool {
	return s.Subtitle
}

func (s *CreateViralReplicaTaskRequestParameters) SetAiWatermark(v bool) *CreateViralReplicaTaskRequestParameters {
	s.AiWatermark = &v
	return s
}

func (s *CreateViralReplicaTaskRequestParameters) SetBrandWatermark(v bool) *CreateViralReplicaTaskRequestParameters {
	s.BrandWatermark = &v
	return s
}

func (s *CreateViralReplicaTaskRequestParameters) SetDuration(v int32) *CreateViralReplicaTaskRequestParameters {
	s.Duration = &v
	return s
}

func (s *CreateViralReplicaTaskRequestParameters) SetLanguage(v string) *CreateViralReplicaTaskRequestParameters {
	s.Language = &v
	return s
}

func (s *CreateViralReplicaTaskRequestParameters) SetResolution(v string) *CreateViralReplicaTaskRequestParameters {
	s.Resolution = &v
	return s
}

func (s *CreateViralReplicaTaskRequestParameters) SetSize(v string) *CreateViralReplicaTaskRequestParameters {
	s.Size = &v
	return s
}

func (s *CreateViralReplicaTaskRequestParameters) SetSubtitle(v bool) *CreateViralReplicaTaskRequestParameters {
	s.Subtitle = &v
	return s
}

func (s *CreateViralReplicaTaskRequestParameters) Validate() error {
	return dara.Validate(s)
}
