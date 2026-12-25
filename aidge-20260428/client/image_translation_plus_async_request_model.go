// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iImageTranslationPlusAsyncRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBizId(v string) *ImageTranslationPlusAsyncRequest
	GetBizId() *string
	SetDomainHint(v string) *ImageTranslationPlusAsyncRequest
	GetDomainHint() *string
	SetGlossary(v string) *ImageTranslationPlusAsyncRequest
	GetGlossary() *string
	SetImageUrl(v string) *ImageTranslationPlusAsyncRequest
	GetImageUrl() *string
	SetIncludingProductArea(v bool) *ImageTranslationPlusAsyncRequest
	GetIncludingProductArea() *bool
	SetSourceLanguage(v string) *ImageTranslationPlusAsyncRequest
	GetSourceLanguage() *string
	SetTargetLanguage(v string) *ImageTranslationPlusAsyncRequest
	GetTargetLanguage() *string
	SetTranslatingBrandInTheProduct(v bool) *ImageTranslationPlusAsyncRequest
	GetTranslatingBrandInTheProduct() *bool
	SetUseImageEditor(v bool) *ImageTranslationPlusAsyncRequest
	GetUseImageEditor() *bool
}

type ImageTranslationPlusAsyncRequest struct {
	// The business order ID of the caller. This ID is recorded when the task is accepted and returned as is when you query the asynchronous task results.
	//
	// example:
	//
	// order-20260928-001
	BizId *string `json:"BizId,omitempty" xml:"BizId,omitempty"`
	// The custom translation style prompt, which includes the translation domain, tone, expression style, and terminology preferences. This parameter is optional. The prompt must be in English and contain no more than 200 words.
	//
	// example:
	//
	// DomainHint
	DomainHint *string `json:"DomainHint,omitempty" xml:"DomainHint,omitempty"`
	// The ID of the intervention glossary. You must create the glossary in the console and provide its ID. If this parameter is left empty, the translation results are not modified.
	//
	// example:
	//
	// glossary_1
	Glossary *string `json:"Glossary,omitempty" xml:"Glossary,omitempty"`
	// • Image URL: The URL must be publicly accessible.
	//
	// • Format: PNG, JPEG, JPG, BMP, or WebP.
	//
	// • Pixels: The aspect ratio must be less than or equal to 10, and the length of a single side must be between 15 pixels and 8,000 pixels.
	//
	// • File size: The original file size must be less than or equal to 10 MB.
	//
	// This parameter is required.
	//
	// example:
	//
	// https://example.com/image.jpg
	ImageUrl *string `json:"ImageUrl,omitempty" xml:"ImageUrl,omitempty"`
	// Specifies whether to translate the text on the subject of the image. Default value: false. If you set this parameter to false, subject information such as the product name is protected from being translated.
	//
	// example:
	//
	// false
	IncludingProductArea *bool `json:"IncludingProductArea,omitempty" xml:"IncludingProductArea,omitempty"`
	// The source language code. Automatic detection is supported when this parameter is set to auto. For supported language pairs, see the sections below.
	//
	// This parameter is required.
	//
	// example:
	//
	// zh
	SourceLanguage *string `json:"SourceLanguage,omitempty" xml:"SourceLanguage,omitempty"`
	// The target language code. For supported language pairs, see the section below.
	//
	// This parameter is required.
	//
	// example:
	//
	// en
	TargetLanguage *string `json:"TargetLanguage,omitempty" xml:"TargetLanguage,omitempty"`
	// Specifies whether to translate the brand names in the image. Default value: false, which indicates that brand names are not translated.
	//
	// example:
	//
	// false
	TranslatingBrandInTheProduct *bool `json:"TranslatingBrandInTheProduct,omitempty" xml:"TranslatingBrandInTheProduct,omitempty"`
	// Specifies whether to return layout information such as the position, font, and color of the text. If you set this parameter to true, layer information is returned, and you can connect to an image editor for secondary editing. Default value: false. If you set this parameter to true, the response additionally returns the editor protocol Data.GenFiles, which includes the source image SrcImage, editor details EditInfo, and translation results ResultList. For complete fields, refer to the image translation editor protocol.
	//
	// example:
	//
	// true
	UseImageEditor *bool `json:"UseImageEditor,omitempty" xml:"UseImageEditor,omitempty"`
}

func (s ImageTranslationPlusAsyncRequest) String() string {
	return dara.Prettify(s)
}

func (s ImageTranslationPlusAsyncRequest) GoString() string {
	return s.String()
}

func (s *ImageTranslationPlusAsyncRequest) GetBizId() *string {
	return s.BizId
}

func (s *ImageTranslationPlusAsyncRequest) GetDomainHint() *string {
	return s.DomainHint
}

func (s *ImageTranslationPlusAsyncRequest) GetGlossary() *string {
	return s.Glossary
}

func (s *ImageTranslationPlusAsyncRequest) GetImageUrl() *string {
	return s.ImageUrl
}

func (s *ImageTranslationPlusAsyncRequest) GetIncludingProductArea() *bool {
	return s.IncludingProductArea
}

func (s *ImageTranslationPlusAsyncRequest) GetSourceLanguage() *string {
	return s.SourceLanguage
}

func (s *ImageTranslationPlusAsyncRequest) GetTargetLanguage() *string {
	return s.TargetLanguage
}

func (s *ImageTranslationPlusAsyncRequest) GetTranslatingBrandInTheProduct() *bool {
	return s.TranslatingBrandInTheProduct
}

func (s *ImageTranslationPlusAsyncRequest) GetUseImageEditor() *bool {
	return s.UseImageEditor
}

func (s *ImageTranslationPlusAsyncRequest) SetBizId(v string) *ImageTranslationPlusAsyncRequest {
	s.BizId = &v
	return s
}

func (s *ImageTranslationPlusAsyncRequest) SetDomainHint(v string) *ImageTranslationPlusAsyncRequest {
	s.DomainHint = &v
	return s
}

func (s *ImageTranslationPlusAsyncRequest) SetGlossary(v string) *ImageTranslationPlusAsyncRequest {
	s.Glossary = &v
	return s
}

func (s *ImageTranslationPlusAsyncRequest) SetImageUrl(v string) *ImageTranslationPlusAsyncRequest {
	s.ImageUrl = &v
	return s
}

func (s *ImageTranslationPlusAsyncRequest) SetIncludingProductArea(v bool) *ImageTranslationPlusAsyncRequest {
	s.IncludingProductArea = &v
	return s
}

func (s *ImageTranslationPlusAsyncRequest) SetSourceLanguage(v string) *ImageTranslationPlusAsyncRequest {
	s.SourceLanguage = &v
	return s
}

func (s *ImageTranslationPlusAsyncRequest) SetTargetLanguage(v string) *ImageTranslationPlusAsyncRequest {
	s.TargetLanguage = &v
	return s
}

func (s *ImageTranslationPlusAsyncRequest) SetTranslatingBrandInTheProduct(v bool) *ImageTranslationPlusAsyncRequest {
	s.TranslatingBrandInTheProduct = &v
	return s
}

func (s *ImageTranslationPlusAsyncRequest) SetUseImageEditor(v bool) *ImageTranslationPlusAsyncRequest {
	s.UseImageEditor = &v
	return s
}

func (s *ImageTranslationPlusAsyncRequest) Validate() error {
	return dara.Validate(s)
}
