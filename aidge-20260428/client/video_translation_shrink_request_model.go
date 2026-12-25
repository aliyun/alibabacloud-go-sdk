// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iVideoTranslationShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBizCode(v string) *VideoTranslationShrinkRequest
	GetBizCode() *string
	SetCapabilitiesShrink(v string) *VideoTranslationShrinkRequest
	GetCapabilitiesShrink() *string
	SetEnableLipSync(v bool) *VideoTranslationShrinkRequest
	GetEnableLipSync() *bool
	SetEnableQualityCheck(v bool) *VideoTranslationShrinkRequest
	GetEnableQualityCheck() *bool
	SetEnhanceSpeechClarity(v bool) *VideoTranslationShrinkRequest
	GetEnhanceSpeechClarity() *bool
	SetEraseOnly(v bool) *VideoTranslationShrinkRequest
	GetEraseOnly() *bool
	SetRemoveLogo(v bool) *VideoTranslationShrinkRequest
	GetRemoveLogo() *bool
	SetSourceLanguage(v string) *VideoTranslationShrinkRequest
	GetSourceLanguage() *string
	SetSubtitleMode(v string) *VideoTranslationShrinkRequest
	GetSubtitleMode() *string
	SetTargetLanguage(v string) *VideoTranslationShrinkRequest
	GetTargetLanguage() *string
	SetVideoUrl(v string) *VideoTranslationShrinkRequest
	GetVideoUrl() *string
}

type VideoTranslationShrinkRequest struct {
	// The font business code.
	//
	// example:
	//
	// BizCode
	BizCode *string `json:"BizCode,omitempty" xml:"BizCode,omitempty"`
	// The list of translation capabilities. Valid values: speech and visual. You can select both. At least one capability must be specified. Duplicate values are not accepted.
	//
	// This parameter is required.
	CapabilitiesShrink *string `json:"Capabilities,omitempty" xml:"Capabilities,omitempty"`
	// Specifies whether to enable lip sync. Default value: false.
	//
	// example:
	//
	// false
	EnableLipSync *bool `json:"EnableLipSync,omitempty" xml:"EnableLipSync,omitempty"`
	// Specifies whether to enable the quality check for on-screen text processing. This parameter takes effect only when the Capabilities parameter includes visual and is explicitly set to true. If only speech is selected, this parameter is ignored. The system does not perform quality checks, return quality check fields, or report errors due to this parameter. Enabling the quality check may increase the waiting time. Do not enable it unless necessary. Default value: false.
	//
	// example:
	//
	// false
	EnableQualityCheck *bool `json:"EnableQualityCheck,omitempty" xml:"EnableQualityCheck,omitempty"`
	// Specifies whether to enable speech clarity enhancement. Default value: false. This parameter takes effect only when Capabilities includes speech.
	EnhanceSpeechClarity *bool `json:"EnhanceSpeechClarity,omitempty" xml:"EnhanceSpeechClarity,omitempty"`
	// Specifies whether to only erase on-screen text without translation. This parameter is valid only when the Capabilities parameter includes visual. Valid values:
	//
	// - true: Erases only the on-screen text without translation.
	//
	// - false: Translates the on-screen text.
	//
	// Default value: false.
	//
	// example:
	//
	// false
	EraseOnly *bool `json:"EraseOnly,omitempty" xml:"EraseOnly,omitempty"`
	// Specifies whether to erase brand logos. This parameter is valid only when the Capabilities parameter includes visual. Valid values:
	//
	// - true: Erases brand logos.
	//
	// - false: Retains brand logos.
	//
	// Default value: false. This parameter is independent of the EraseOnly parameter.
	//
	// example:
	//
	// false
	RemoveLogo *bool `json:"RemoveLogo,omitempty" xml:"RemoveLogo,omitempty"`
	// The language of the original video (source language). For supported languages, see Language support.
	//
	// example:
	//
	// zh
	SourceLanguage *string `json:"SourceLanguage,omitempty" xml:"SourceLanguage,omitempty"`
	// Specifies the subtitle processing mode. This parameter is valid only when the Capabilities parameter includes speech. Valid values:
	//
	// - erase: Erases only the original subtitles.
	//
	// - replace: Replaces the original subtitles with translated subtitles. The original subtitles are erased and subtitles synchronized with the translated speech are added.
	//
	// - If this parameter is not specified, the original subtitles are not processed. The original subtitles are not erased and no new subtitles are added.
	//
	// example:
	//
	// replace
	SubtitleMode *string `json:"SubtitleMode,omitempty" xml:"SubtitleMode,omitempty"`
	// Required when the Capabilities parameter includes speech. If only visual is included and EraseOnly is set to true, this parameter is optional and is ignored if provided. Required in all other cases.
	//
	// example:
	//
	// en
	TargetLanguage *string `json:"TargetLanguage,omitempty" xml:"TargetLanguage,omitempty"`
	// The URL of the video (MP4/MOV, ≤ 200 MB).
	//
	// This parameter is required.
	//
	// example:
	//
	// https://cdn.example.com/product-demo.mp4
	VideoUrl *string `json:"VideoUrl,omitempty" xml:"VideoUrl,omitempty"`
}

func (s VideoTranslationShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s VideoTranslationShrinkRequest) GoString() string {
	return s.String()
}

func (s *VideoTranslationShrinkRequest) GetBizCode() *string {
	return s.BizCode
}

func (s *VideoTranslationShrinkRequest) GetCapabilitiesShrink() *string {
	return s.CapabilitiesShrink
}

func (s *VideoTranslationShrinkRequest) GetEnableLipSync() *bool {
	return s.EnableLipSync
}

func (s *VideoTranslationShrinkRequest) GetEnableQualityCheck() *bool {
	return s.EnableQualityCheck
}

func (s *VideoTranslationShrinkRequest) GetEnhanceSpeechClarity() *bool {
	return s.EnhanceSpeechClarity
}

func (s *VideoTranslationShrinkRequest) GetEraseOnly() *bool {
	return s.EraseOnly
}

func (s *VideoTranslationShrinkRequest) GetRemoveLogo() *bool {
	return s.RemoveLogo
}

func (s *VideoTranslationShrinkRequest) GetSourceLanguage() *string {
	return s.SourceLanguage
}

func (s *VideoTranslationShrinkRequest) GetSubtitleMode() *string {
	return s.SubtitleMode
}

func (s *VideoTranslationShrinkRequest) GetTargetLanguage() *string {
	return s.TargetLanguage
}

func (s *VideoTranslationShrinkRequest) GetVideoUrl() *string {
	return s.VideoUrl
}

func (s *VideoTranslationShrinkRequest) SetBizCode(v string) *VideoTranslationShrinkRequest {
	s.BizCode = &v
	return s
}

func (s *VideoTranslationShrinkRequest) SetCapabilitiesShrink(v string) *VideoTranslationShrinkRequest {
	s.CapabilitiesShrink = &v
	return s
}

func (s *VideoTranslationShrinkRequest) SetEnableLipSync(v bool) *VideoTranslationShrinkRequest {
	s.EnableLipSync = &v
	return s
}

func (s *VideoTranslationShrinkRequest) SetEnableQualityCheck(v bool) *VideoTranslationShrinkRequest {
	s.EnableQualityCheck = &v
	return s
}

func (s *VideoTranslationShrinkRequest) SetEnhanceSpeechClarity(v bool) *VideoTranslationShrinkRequest {
	s.EnhanceSpeechClarity = &v
	return s
}

func (s *VideoTranslationShrinkRequest) SetEraseOnly(v bool) *VideoTranslationShrinkRequest {
	s.EraseOnly = &v
	return s
}

func (s *VideoTranslationShrinkRequest) SetRemoveLogo(v bool) *VideoTranslationShrinkRequest {
	s.RemoveLogo = &v
	return s
}

func (s *VideoTranslationShrinkRequest) SetSourceLanguage(v string) *VideoTranslationShrinkRequest {
	s.SourceLanguage = &v
	return s
}

func (s *VideoTranslationShrinkRequest) SetSubtitleMode(v string) *VideoTranslationShrinkRequest {
	s.SubtitleMode = &v
	return s
}

func (s *VideoTranslationShrinkRequest) SetTargetLanguage(v string) *VideoTranslationShrinkRequest {
	s.TargetLanguage = &v
	return s
}

func (s *VideoTranslationShrinkRequest) SetVideoUrl(v string) *VideoTranslationShrinkRequest {
	s.VideoUrl = &v
	return s
}

func (s *VideoTranslationShrinkRequest) Validate() error {
	return dara.Validate(s)
}
