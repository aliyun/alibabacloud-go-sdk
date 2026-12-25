// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iProductVideoGenerationShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAspectRatio(v string) *ProductVideoGenerationShrinkRequest
	GetAspectRatio() *string
	SetAudioMode(v string) *ProductVideoGenerationShrinkRequest
	GetAudioMode() *string
	SetDuration(v int64) *ProductVideoGenerationShrinkRequest
	GetDuration() *int64
	SetModel(v string) *ProductVideoGenerationShrinkRequest
	GetModel() *string
	SetProductImagesShrink(v string) *ProductVideoGenerationShrinkRequest
	GetProductImagesShrink() *string
	SetProductTitle(v string) *ProductVideoGenerationShrinkRequest
	GetProductTitle() *string
	SetResolution(v string) *ProductVideoGenerationShrinkRequest
	GetResolution() *string
	SetScript(v string) *ProductVideoGenerationShrinkRequest
	GetScript() *string
}

type ProductVideoGenerationShrinkRequest struct {
	// example:
	//
	// 9:16
	AspectRatio *string `json:"aspect_ratio,omitempty" xml:"aspect_ratio,omitempty"`
	// example:
	//
	// auto
	AudioMode *string `json:"audio_mode,omitempty" xml:"audio_mode,omitempty"`
	// example:
	//
	// 15
	Duration *int64 `json:"duration,omitempty" xml:"duration,omitempty"`
	// example:
	//
	// standard
	Model *string `json:"model,omitempty" xml:"model,omitempty"`
	// This parameter is required.
	ProductImagesShrink *string `json:"product_images,omitempty" xml:"product_images,omitempty"`
	// This parameter is required.
	//
	// example:
	//
	// 白色简约陶瓷马克杯
	ProductTitle *string `json:"product_title,omitempty" xml:"product_title,omitempty"`
	// example:
	//
	// 720P
	Resolution *string `json:"resolution,omitempty" xml:"resolution,omitempty"`
	// example:
	//
	// create a dog
	Script *string `json:"script,omitempty" xml:"script,omitempty"`
}

func (s ProductVideoGenerationShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s ProductVideoGenerationShrinkRequest) GoString() string {
	return s.String()
}

func (s *ProductVideoGenerationShrinkRequest) GetAspectRatio() *string {
	return s.AspectRatio
}

func (s *ProductVideoGenerationShrinkRequest) GetAudioMode() *string {
	return s.AudioMode
}

func (s *ProductVideoGenerationShrinkRequest) GetDuration() *int64 {
	return s.Duration
}

func (s *ProductVideoGenerationShrinkRequest) GetModel() *string {
	return s.Model
}

func (s *ProductVideoGenerationShrinkRequest) GetProductImagesShrink() *string {
	return s.ProductImagesShrink
}

func (s *ProductVideoGenerationShrinkRequest) GetProductTitle() *string {
	return s.ProductTitle
}

func (s *ProductVideoGenerationShrinkRequest) GetResolution() *string {
	return s.Resolution
}

func (s *ProductVideoGenerationShrinkRequest) GetScript() *string {
	return s.Script
}

func (s *ProductVideoGenerationShrinkRequest) SetAspectRatio(v string) *ProductVideoGenerationShrinkRequest {
	s.AspectRatio = &v
	return s
}

func (s *ProductVideoGenerationShrinkRequest) SetAudioMode(v string) *ProductVideoGenerationShrinkRequest {
	s.AudioMode = &v
	return s
}

func (s *ProductVideoGenerationShrinkRequest) SetDuration(v int64) *ProductVideoGenerationShrinkRequest {
	s.Duration = &v
	return s
}

func (s *ProductVideoGenerationShrinkRequest) SetModel(v string) *ProductVideoGenerationShrinkRequest {
	s.Model = &v
	return s
}

func (s *ProductVideoGenerationShrinkRequest) SetProductImagesShrink(v string) *ProductVideoGenerationShrinkRequest {
	s.ProductImagesShrink = &v
	return s
}

func (s *ProductVideoGenerationShrinkRequest) SetProductTitle(v string) *ProductVideoGenerationShrinkRequest {
	s.ProductTitle = &v
	return s
}

func (s *ProductVideoGenerationShrinkRequest) SetResolution(v string) *ProductVideoGenerationShrinkRequest {
	s.Resolution = &v
	return s
}

func (s *ProductVideoGenerationShrinkRequest) SetScript(v string) *ProductVideoGenerationShrinkRequest {
	s.Script = &v
	return s
}

func (s *ProductVideoGenerationShrinkRequest) Validate() error {
	return dara.Validate(s)
}
