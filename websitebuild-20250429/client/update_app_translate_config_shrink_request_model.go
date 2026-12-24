// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateAppTranslateConfigShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBizId(v string) *UpdateAppTranslateConfigShrinkRequest
	GetBizId() *string
	SetDisplayMode(v string) *UpdateAppTranslateConfigShrinkRequest
	GetDisplayMode() *string
	SetEnabled(v bool) *UpdateAppTranslateConfigShrinkRequest
	GetEnabled() *bool
	SetSkipBotTranslate(v bool) *UpdateAppTranslateConfigShrinkRequest
	GetSkipBotTranslate() *bool
	SetSourceLanguage(v string) *UpdateAppTranslateConfigShrinkRequest
	GetSourceLanguage() *string
	SetTargetLanguagesShrink(v string) *UpdateAppTranslateConfigShrinkRequest
	GetTargetLanguagesShrink() *string
	SetTargetSelector(v string) *UpdateAppTranslateConfigShrinkRequest
	GetTargetSelector() *string
}

type UpdateAppTranslateConfigShrinkRequest struct {
	// The business ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// WS20250731233102000001
	BizId *string `json:"BizId,omitempty" xml:"BizId,omitempty"`
	// The display mode of the frontend switcher. Valid values: floating (default), selector, and preset.
	//
	// example:
	//
	// floating
	DisplayMode *string `json:"DisplayMode,omitempty" xml:"DisplayMode,omitempty"`
	// Specifies whether the translation feature is enabled.
	//
	// This parameter is required.
	//
	// example:
	//
	// true
	Enabled *bool `json:"Enabled,omitempty" xml:"Enabled,omitempty"`
	// Specifies whether to skip real-time translation when a crawler user agent is detected. Default value: false.
	//
	// example:
	//
	// false
	SkipBotTranslate *bool `json:"SkipBotTranslate,omitempty" xml:"SkipBotTranslate,omitempty"`
	// The standard code of the website source language, such as zh-CN. This parameter is required when translation is enabled.
	//
	// example:
	//
	// zh-CN
	SourceLanguage *string `json:"SourceLanguage,omitempty" xml:"SourceLanguage,omitempty"`
	// The list of standard codes for enabled target languages. This parameter is required when translation is enabled and must contain at least one item.
	TargetLanguagesShrink *string `json:"TargetLanguages,omitempty" xml:"TargetLanguages,omitempty"`
	// The target DOM CSS selector when displayMode is set to selector.
	//
	// example:
	//
	// #lang-switch
	TargetSelector *string `json:"TargetSelector,omitempty" xml:"TargetSelector,omitempty"`
}

func (s UpdateAppTranslateConfigShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateAppTranslateConfigShrinkRequest) GoString() string {
	return s.String()
}

func (s *UpdateAppTranslateConfigShrinkRequest) GetBizId() *string {
	return s.BizId
}

func (s *UpdateAppTranslateConfigShrinkRequest) GetDisplayMode() *string {
	return s.DisplayMode
}

func (s *UpdateAppTranslateConfigShrinkRequest) GetEnabled() *bool {
	return s.Enabled
}

func (s *UpdateAppTranslateConfigShrinkRequest) GetSkipBotTranslate() *bool {
	return s.SkipBotTranslate
}

func (s *UpdateAppTranslateConfigShrinkRequest) GetSourceLanguage() *string {
	return s.SourceLanguage
}

func (s *UpdateAppTranslateConfigShrinkRequest) GetTargetLanguagesShrink() *string {
	return s.TargetLanguagesShrink
}

func (s *UpdateAppTranslateConfigShrinkRequest) GetTargetSelector() *string {
	return s.TargetSelector
}

func (s *UpdateAppTranslateConfigShrinkRequest) SetBizId(v string) *UpdateAppTranslateConfigShrinkRequest {
	s.BizId = &v
	return s
}

func (s *UpdateAppTranslateConfigShrinkRequest) SetDisplayMode(v string) *UpdateAppTranslateConfigShrinkRequest {
	s.DisplayMode = &v
	return s
}

func (s *UpdateAppTranslateConfigShrinkRequest) SetEnabled(v bool) *UpdateAppTranslateConfigShrinkRequest {
	s.Enabled = &v
	return s
}

func (s *UpdateAppTranslateConfigShrinkRequest) SetSkipBotTranslate(v bool) *UpdateAppTranslateConfigShrinkRequest {
	s.SkipBotTranslate = &v
	return s
}

func (s *UpdateAppTranslateConfigShrinkRequest) SetSourceLanguage(v string) *UpdateAppTranslateConfigShrinkRequest {
	s.SourceLanguage = &v
	return s
}

func (s *UpdateAppTranslateConfigShrinkRequest) SetTargetLanguagesShrink(v string) *UpdateAppTranslateConfigShrinkRequest {
	s.TargetLanguagesShrink = &v
	return s
}

func (s *UpdateAppTranslateConfigShrinkRequest) SetTargetSelector(v string) *UpdateAppTranslateConfigShrinkRequest {
	s.TargetSelector = &v
	return s
}

func (s *UpdateAppTranslateConfigShrinkRequest) Validate() error {
	return dara.Validate(s)
}
