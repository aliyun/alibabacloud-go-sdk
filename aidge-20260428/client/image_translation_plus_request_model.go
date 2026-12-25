// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iImageTranslationPlusRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDomainHint(v string) *ImageTranslationPlusRequest
	GetDomainHint() *string
	SetGlossary(v string) *ImageTranslationPlusRequest
	GetGlossary() *string
	SetImageUrl(v string) *ImageTranslationPlusRequest
	GetImageUrl() *string
	SetIncludingProductArea(v bool) *ImageTranslationPlusRequest
	GetIncludingProductArea() *bool
	SetSourceLanguage(v string) *ImageTranslationPlusRequest
	GetSourceLanguage() *string
	SetTargetLanguage(v string) *ImageTranslationPlusRequest
	GetTargetLanguage() *string
	SetTranslatingBrandInTheProduct(v bool) *ImageTranslationPlusRequest
	GetTranslatingBrandInTheProduct() *bool
	SetUseImageEditor(v bool) *ImageTranslationPlusRequest
	GetUseImageEditor() *bool
}

type ImageTranslationPlusRequest struct {
	// The custom translation style prompt, which includes the translation domain, tone, expression style, and terminology preferences. The prompt must not exceed 200 words.
	//
	// example:
	//
	// DomainHint
	DomainHint *string `json:"DomainHint,omitempty" xml:"DomainHint,omitempty"`
	// The ID of the intervention glossary. You must create the glossary in the console and provide its ID. If this parameter is left empty, the translation results are not modified.
	//
	// example:
	//
	// glossary-001
	Glossary *string `json:"Glossary,omitempty" xml:"Glossary,omitempty"`
	// 	- Image URL: The image must be accessible over the Internet.
	//
	// 	- Format: PNG, JPEG, JPG, BMP, or WebP.
	//
	// 	- Pixels: The aspect ratio must be less than or equal to 10, and the length of a single side must be between 15 pixels and 8,000 pixels.
	//
	// 	- File size: The original file size must be less than or equal to 10 MB.
	//
	// This parameter is required.
	//
	// example:
	//
	// https://img.alicdn.com/example.png
	ImageUrl *string `json:"ImageUrl,omitempty" xml:"ImageUrl,omitempty"`
	// Specifies whether to translate the text on the image subject. Default value: false. If you set this parameter to false, the subject information such as the product name is not translated.
	//
	// example:
	//
	// false
	IncludingProductArea *bool `json:"IncludingProductArea,omitempty" xml:"IncludingProductArea,omitempty"`
	// The source language code. Automatic detection is supported when this parameter is set to auto. For supported language pairs, see the following sections.
	//
	// This parameter is required.
	//
	// example:
	//
	// zh
	SourceLanguage *string `json:"SourceLanguage,omitempty" xml:"SourceLanguage,omitempty"`
	// The target language code. For supported language pairs, see the following section.
	//
	// This parameter is required.
	//
	// example:
	//
	// en
	TargetLanguage *string `json:"TargetLanguage,omitempty" xml:"TargetLanguage,omitempty"`
	// Specifies whether to translate brand names in the image. Default value: false, which indicates that brand names are not translated.
	//
	// example:
	//
	// false
	TranslatingBrandInTheProduct *bool `json:"TranslatingBrandInTheProduct,omitempty" xml:"TranslatingBrandInTheProduct,omitempty"`
	// Specifies whether to return layout information such as the position, font, and color of the text.
	//
	// If you set this parameter to true, layer information is returned, and you can connect to an image editor for secondary editing. Default value: false.
	//
	// If you set this parameter to true, the response additionally returns the editor protocol Data.GenFiles, which includes the original image SrcImage, editor details EditInfo, and translation results ResultList. For complete field descriptions, see the image translation editor protocol.
	//
	// example:
	//
	// false
	UseImageEditor *bool `json:"UseImageEditor,omitempty" xml:"UseImageEditor,omitempty"`
}

func (s ImageTranslationPlusRequest) String() string {
	return dara.Prettify(s)
}

func (s ImageTranslationPlusRequest) GoString() string {
	return s.String()
}

func (s *ImageTranslationPlusRequest) GetDomainHint() *string {
	return s.DomainHint
}

func (s *ImageTranslationPlusRequest) GetGlossary() *string {
	return s.Glossary
}

func (s *ImageTranslationPlusRequest) GetImageUrl() *string {
	return s.ImageUrl
}

func (s *ImageTranslationPlusRequest) GetIncludingProductArea() *bool {
	return s.IncludingProductArea
}

func (s *ImageTranslationPlusRequest) GetSourceLanguage() *string {
	return s.SourceLanguage
}

func (s *ImageTranslationPlusRequest) GetTargetLanguage() *string {
	return s.TargetLanguage
}

func (s *ImageTranslationPlusRequest) GetTranslatingBrandInTheProduct() *bool {
	return s.TranslatingBrandInTheProduct
}

func (s *ImageTranslationPlusRequest) GetUseImageEditor() *bool {
	return s.UseImageEditor
}

func (s *ImageTranslationPlusRequest) SetDomainHint(v string) *ImageTranslationPlusRequest {
	s.DomainHint = &v
	return s
}

func (s *ImageTranslationPlusRequest) SetGlossary(v string) *ImageTranslationPlusRequest {
	s.Glossary = &v
	return s
}

func (s *ImageTranslationPlusRequest) SetImageUrl(v string) *ImageTranslationPlusRequest {
	s.ImageUrl = &v
	return s
}

func (s *ImageTranslationPlusRequest) SetIncludingProductArea(v bool) *ImageTranslationPlusRequest {
	s.IncludingProductArea = &v
	return s
}

func (s *ImageTranslationPlusRequest) SetSourceLanguage(v string) *ImageTranslationPlusRequest {
	s.SourceLanguage = &v
	return s
}

func (s *ImageTranslationPlusRequest) SetTargetLanguage(v string) *ImageTranslationPlusRequest {
	s.TargetLanguage = &v
	return s
}

func (s *ImageTranslationPlusRequest) SetTranslatingBrandInTheProduct(v bool) *ImageTranslationPlusRequest {
	s.TranslatingBrandInTheProduct = &v
	return s
}

func (s *ImageTranslationPlusRequest) SetUseImageEditor(v bool) *ImageTranslationPlusRequest {
	s.UseImageEditor = &v
	return s
}

func (s *ImageTranslationPlusRequest) Validate() error {
	return dara.Validate(s)
}
