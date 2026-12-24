// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateAppTranslateConfigRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBizId(v string) *UpdateAppTranslateConfigRequest
	GetBizId() *string
	SetDisplayMode(v string) *UpdateAppTranslateConfigRequest
	GetDisplayMode() *string
	SetEnabled(v bool) *UpdateAppTranslateConfigRequest
	GetEnabled() *bool
	SetSkipBotTranslate(v bool) *UpdateAppTranslateConfigRequest
	GetSkipBotTranslate() *bool
	SetSourceLanguage(v string) *UpdateAppTranslateConfigRequest
	GetSourceLanguage() *string
	SetTargetLanguages(v []*string) *UpdateAppTranslateConfigRequest
	GetTargetLanguages() []*string
	SetTargetSelector(v string) *UpdateAppTranslateConfigRequest
	GetTargetSelector() *string
}

type UpdateAppTranslateConfigRequest struct {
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
	TargetLanguages []*string `json:"TargetLanguages,omitempty" xml:"TargetLanguages,omitempty" type:"Repeated"`
	// The target DOM CSS selector when displayMode is set to selector.
	//
	// example:
	//
	// #lang-switch
	TargetSelector *string `json:"TargetSelector,omitempty" xml:"TargetSelector,omitempty"`
}

func (s UpdateAppTranslateConfigRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateAppTranslateConfigRequest) GoString() string {
	return s.String()
}

func (s *UpdateAppTranslateConfigRequest) GetBizId() *string {
	return s.BizId
}

func (s *UpdateAppTranslateConfigRequest) GetDisplayMode() *string {
	return s.DisplayMode
}

func (s *UpdateAppTranslateConfigRequest) GetEnabled() *bool {
	return s.Enabled
}

func (s *UpdateAppTranslateConfigRequest) GetSkipBotTranslate() *bool {
	return s.SkipBotTranslate
}

func (s *UpdateAppTranslateConfigRequest) GetSourceLanguage() *string {
	return s.SourceLanguage
}

func (s *UpdateAppTranslateConfigRequest) GetTargetLanguages() []*string {
	return s.TargetLanguages
}

func (s *UpdateAppTranslateConfigRequest) GetTargetSelector() *string {
	return s.TargetSelector
}

func (s *UpdateAppTranslateConfigRequest) SetBizId(v string) *UpdateAppTranslateConfigRequest {
	s.BizId = &v
	return s
}

func (s *UpdateAppTranslateConfigRequest) SetDisplayMode(v string) *UpdateAppTranslateConfigRequest {
	s.DisplayMode = &v
	return s
}

func (s *UpdateAppTranslateConfigRequest) SetEnabled(v bool) *UpdateAppTranslateConfigRequest {
	s.Enabled = &v
	return s
}

func (s *UpdateAppTranslateConfigRequest) SetSkipBotTranslate(v bool) *UpdateAppTranslateConfigRequest {
	s.SkipBotTranslate = &v
	return s
}

func (s *UpdateAppTranslateConfigRequest) SetSourceLanguage(v string) *UpdateAppTranslateConfigRequest {
	s.SourceLanguage = &v
	return s
}

func (s *UpdateAppTranslateConfigRequest) SetTargetLanguages(v []*string) *UpdateAppTranslateConfigRequest {
	s.TargetLanguages = v
	return s
}

func (s *UpdateAppTranslateConfigRequest) SetTargetSelector(v string) *UpdateAppTranslateConfigRequest {
	s.TargetSelector = &v
	return s
}

func (s *UpdateAppTranslateConfigRequest) Validate() error {
	return dara.Validate(s)
}
