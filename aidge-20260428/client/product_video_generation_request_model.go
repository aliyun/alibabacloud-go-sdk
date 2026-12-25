// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iProductVideoGenerationRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAspectRatio(v string) *ProductVideoGenerationRequest
	GetAspectRatio() *string
	SetAudioMode(v string) *ProductVideoGenerationRequest
	GetAudioMode() *string
	SetDuration(v int64) *ProductVideoGenerationRequest
	GetDuration() *int64
	SetModel(v string) *ProductVideoGenerationRequest
	GetModel() *string
	SetProductImages(v []*string) *ProductVideoGenerationRequest
	GetProductImages() []*string
	SetProductTitle(v string) *ProductVideoGenerationRequest
	GetProductTitle() *string
	SetResolution(v string) *ProductVideoGenerationRequest
	GetResolution() *string
	SetScript(v string) *ProductVideoGenerationRequest
	GetScript() *string
}

type ProductVideoGenerationRequest struct {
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
	ProductImages []*string `json:"product_images,omitempty" xml:"product_images,omitempty" type:"Repeated"`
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

func (s ProductVideoGenerationRequest) String() string {
	return dara.Prettify(s)
}

func (s ProductVideoGenerationRequest) GoString() string {
	return s.String()
}

func (s *ProductVideoGenerationRequest) GetAspectRatio() *string {
	return s.AspectRatio
}

func (s *ProductVideoGenerationRequest) GetAudioMode() *string {
	return s.AudioMode
}

func (s *ProductVideoGenerationRequest) GetDuration() *int64 {
	return s.Duration
}

func (s *ProductVideoGenerationRequest) GetModel() *string {
	return s.Model
}

func (s *ProductVideoGenerationRequest) GetProductImages() []*string {
	return s.ProductImages
}

func (s *ProductVideoGenerationRequest) GetProductTitle() *string {
	return s.ProductTitle
}

func (s *ProductVideoGenerationRequest) GetResolution() *string {
	return s.Resolution
}

func (s *ProductVideoGenerationRequest) GetScript() *string {
	return s.Script
}

func (s *ProductVideoGenerationRequest) SetAspectRatio(v string) *ProductVideoGenerationRequest {
	s.AspectRatio = &v
	return s
}

func (s *ProductVideoGenerationRequest) SetAudioMode(v string) *ProductVideoGenerationRequest {
	s.AudioMode = &v
	return s
}

func (s *ProductVideoGenerationRequest) SetDuration(v int64) *ProductVideoGenerationRequest {
	s.Duration = &v
	return s
}

func (s *ProductVideoGenerationRequest) SetModel(v string) *ProductVideoGenerationRequest {
	s.Model = &v
	return s
}

func (s *ProductVideoGenerationRequest) SetProductImages(v []*string) *ProductVideoGenerationRequest {
	s.ProductImages = v
	return s
}

func (s *ProductVideoGenerationRequest) SetProductTitle(v string) *ProductVideoGenerationRequest {
	s.ProductTitle = &v
	return s
}

func (s *ProductVideoGenerationRequest) SetResolution(v string) *ProductVideoGenerationRequest {
	s.Resolution = &v
	return s
}

func (s *ProductVideoGenerationRequest) SetScript(v string) *ProductVideoGenerationRequest {
	s.Script = &v
	return s
}

func (s *ProductVideoGenerationRequest) Validate() error {
	return dara.Validate(s)
}
