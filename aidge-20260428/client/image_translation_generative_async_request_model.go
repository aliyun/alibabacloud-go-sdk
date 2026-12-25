// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iImageTranslationGenerativeAsyncRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDomainHint(v string) *ImageTranslationGenerativeAsyncRequest
	GetDomainHint() *string
	SetGlossary(v string) *ImageTranslationGenerativeAsyncRequest
	GetGlossary() *string
	SetImageUrl(v string) *ImageTranslationGenerativeAsyncRequest
	GetImageUrl() *string
	SetIncludingProductArea(v bool) *ImageTranslationGenerativeAsyncRequest
	GetIncludingProductArea() *bool
	SetSourceLanguage(v string) *ImageTranslationGenerativeAsyncRequest
	GetSourceLanguage() *string
	SetTargetLanguage(v string) *ImageTranslationGenerativeAsyncRequest
	GetTargetLanguage() *string
	SetTranslatingBrandInTheProduct(v bool) *ImageTranslationGenerativeAsyncRequest
	GetTranslatingBrandInTheProduct() *bool
}

type ImageTranslationGenerativeAsyncRequest struct {
	// The custom translation style prompt, which includes the translation domain, tone, expression style, and terminology preferences. The prompt cannot exceed 200 words.
	//
	// example:
	//
	// Fashion product descriptions
	DomainHint *string `json:"DomainHint,omitempty" xml:"DomainHint,omitempty"`
	// The ID of the intervention glossary. You must create the glossary in the console and provide its ID. If this parameter is left empty, the translation results are not modified.
	//
	// example:
	//
	// glossary_1
	Glossary *string `json:"Glossary,omitempty" xml:"Glossary,omitempty"`
	// 	- Image URL: The image must be accessible over the Internet.
	//
	// 	- Format: PNG, JPEG, JPG, BMP, or WebP.
	//
	// 	- Resolution and size: The width and height cannot exceed 5,000 × 5,000 pixels. The size of the original file cannot exceed 10 MB.
	//
	// This parameter is required.
	//
	// example:
	//
	// https://example.com/image.jpg
	ImageUrl *string `json:"ImageUrl,omitempty" xml:"ImageUrl,omitempty"`
	// Specifies whether to translate the text on the subject of the image. Default value: false. If you set this parameter to false, subject information such as the product name is not translated.
	//
	// example:
	//
	// false
	IncludingProductArea *bool `json:"IncludingProductArea,omitempty" xml:"IncludingProductArea,omitempty"`
	// The source language code. Set this parameter to auto for automatic detection. For supported language pairs, see the following sections.
	//
	// This parameter is required.
	//
	// example:
	//
	// en
	SourceLanguage *string `json:"SourceLanguage,omitempty" xml:"SourceLanguage,omitempty"`
	// The target language code. For supported language pairs, see the following sections.
	//
	// This parameter is required.
	//
	// example:
	//
	// en
	TargetLanguage *string `json:"TargetLanguage,omitempty" xml:"TargetLanguage,omitempty"`
	// Specifies whether to translate the brand name in the image. Default value: false, which indicates that the brand name is not translated.
	//
	// example:
	//
	// false
	TranslatingBrandInTheProduct *bool `json:"TranslatingBrandInTheProduct,omitempty" xml:"TranslatingBrandInTheProduct,omitempty"`
}

func (s ImageTranslationGenerativeAsyncRequest) String() string {
	return dara.Prettify(s)
}

func (s ImageTranslationGenerativeAsyncRequest) GoString() string {
	return s.String()
}

func (s *ImageTranslationGenerativeAsyncRequest) GetDomainHint() *string {
	return s.DomainHint
}

func (s *ImageTranslationGenerativeAsyncRequest) GetGlossary() *string {
	return s.Glossary
}

func (s *ImageTranslationGenerativeAsyncRequest) GetImageUrl() *string {
	return s.ImageUrl
}

func (s *ImageTranslationGenerativeAsyncRequest) GetIncludingProductArea() *bool {
	return s.IncludingProductArea
}

func (s *ImageTranslationGenerativeAsyncRequest) GetSourceLanguage() *string {
	return s.SourceLanguage
}

func (s *ImageTranslationGenerativeAsyncRequest) GetTargetLanguage() *string {
	return s.TargetLanguage
}

func (s *ImageTranslationGenerativeAsyncRequest) GetTranslatingBrandInTheProduct() *bool {
	return s.TranslatingBrandInTheProduct
}

func (s *ImageTranslationGenerativeAsyncRequest) SetDomainHint(v string) *ImageTranslationGenerativeAsyncRequest {
	s.DomainHint = &v
	return s
}

func (s *ImageTranslationGenerativeAsyncRequest) SetGlossary(v string) *ImageTranslationGenerativeAsyncRequest {
	s.Glossary = &v
	return s
}

func (s *ImageTranslationGenerativeAsyncRequest) SetImageUrl(v string) *ImageTranslationGenerativeAsyncRequest {
	s.ImageUrl = &v
	return s
}

func (s *ImageTranslationGenerativeAsyncRequest) SetIncludingProductArea(v bool) *ImageTranslationGenerativeAsyncRequest {
	s.IncludingProductArea = &v
	return s
}

func (s *ImageTranslationGenerativeAsyncRequest) SetSourceLanguage(v string) *ImageTranslationGenerativeAsyncRequest {
	s.SourceLanguage = &v
	return s
}

func (s *ImageTranslationGenerativeAsyncRequest) SetTargetLanguage(v string) *ImageTranslationGenerativeAsyncRequest {
	s.TargetLanguage = &v
	return s
}

func (s *ImageTranslationGenerativeAsyncRequest) SetTranslatingBrandInTheProduct(v bool) *ImageTranslationGenerativeAsyncRequest {
	s.TranslatingBrandInTheProduct = &v
	return s
}

func (s *ImageTranslationGenerativeAsyncRequest) Validate() error {
	return dara.Validate(s)
}
