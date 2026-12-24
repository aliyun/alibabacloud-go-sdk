// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetAppTranslateConfigResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAccessDeniedDetail(v string) *GetAppTranslateConfigResponseBody
	GetAccessDeniedDetail() *string
	SetAllowRetry(v bool) *GetAppTranslateConfigResponseBody
	GetAllowRetry() *bool
	SetAppName(v string) *GetAppTranslateConfigResponseBody
	GetAppName() *string
	SetDynamicCode(v string) *GetAppTranslateConfigResponseBody
	GetDynamicCode() *string
	SetDynamicMessage(v string) *GetAppTranslateConfigResponseBody
	GetDynamicMessage() *string
	SetErrorArgs(v []interface{}) *GetAppTranslateConfigResponseBody
	GetErrorArgs() []interface{}
	SetModule(v *GetAppTranslateConfigResponseBodyModule) *GetAppTranslateConfigResponseBody
	GetModule() *GetAppTranslateConfigResponseBodyModule
	SetRequestId(v string) *GetAppTranslateConfigResponseBody
	GetRequestId() *string
	SetRootErrorCode(v string) *GetAppTranslateConfigResponseBody
	GetRootErrorCode() *string
	SetRootErrorMsg(v string) *GetAppTranslateConfigResponseBody
	GetRootErrorMsg() *string
	SetSynchro(v bool) *GetAppTranslateConfigResponseBody
	GetSynchro() *bool
}

type GetAppTranslateConfigResponseBody struct {
	// The access denied details.
	//
	// example:
	//
	// {}
	AccessDeniedDetail *string `json:"AccessDeniedDetail,omitempty" xml:"AccessDeniedDetail,omitempty"`
	// Indicates whether retries are allowed.
	//
	// example:
	//
	// False
	AllowRetry *bool `json:"AllowRetry,omitempty" xml:"AllowRetry,omitempty"`
	// The application name.
	//
	// example:
	//
	// dewuApp
	AppName *string `json:"AppName,omitempty" xml:"AppName,omitempty"`
	// The dynamic error code.
	//
	// example:
	//
	// ERROR-oo1
	DynamicCode *string `json:"DynamicCode,omitempty" xml:"DynamicCode,omitempty"`
	// The dynamic error message, which is used to replace `%s` in the **ErrMessage*	- response parameter.
	//
	// > If **ErrMessage*	- returns **The Value of Input Parameter %s is not valid*	- and **DynamicMessage*	- returns **DtsJobId**, it indicates that the **DtsJobId*	- request parameter is invalid.
	//
	// example:
	//
	// SYSTEM_ERROR
	DynamicMessage *string `json:"DynamicMessage,omitempty" xml:"DynamicMessage,omitempty"`
	// The error arguments returned.
	ErrorArgs []interface{} `json:"ErrorArgs,omitempty" xml:"ErrorArgs,omitempty" type:"Repeated"`
	// The response data.
	Module *GetAppTranslateConfigResponseBodyModule `json:"Module,omitempty" xml:"Module,omitempty" type:"Struct"`
	// Id of the request
	//
	// example:
	//
	// 6C6B99AC-39EC-5350-874C-204128C905E6
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The error code.
	//
	// example:
	//
	// SYSTEM.ERROR
	RootErrorCode *string `json:"RootErrorCode,omitempty" xml:"RootErrorCode,omitempty"`
	// The exception message.
	//
	// example:
	//
	// System exception
	RootErrorMsg *string `json:"RootErrorMsg,omitempty" xml:"RootErrorMsg,omitempty"`
	// The reserved parameter.
	//
	// example:
	//
	// True
	Synchro *bool `json:"Synchro,omitempty" xml:"Synchro,omitempty"`
}

func (s GetAppTranslateConfigResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetAppTranslateConfigResponseBody) GoString() string {
	return s.String()
}

func (s *GetAppTranslateConfigResponseBody) GetAccessDeniedDetail() *string {
	return s.AccessDeniedDetail
}

func (s *GetAppTranslateConfigResponseBody) GetAllowRetry() *bool {
	return s.AllowRetry
}

func (s *GetAppTranslateConfigResponseBody) GetAppName() *string {
	return s.AppName
}

func (s *GetAppTranslateConfigResponseBody) GetDynamicCode() *string {
	return s.DynamicCode
}

func (s *GetAppTranslateConfigResponseBody) GetDynamicMessage() *string {
	return s.DynamicMessage
}

func (s *GetAppTranslateConfigResponseBody) GetErrorArgs() []interface{} {
	return s.ErrorArgs
}

func (s *GetAppTranslateConfigResponseBody) GetModule() *GetAppTranslateConfigResponseBodyModule {
	return s.Module
}

func (s *GetAppTranslateConfigResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetAppTranslateConfigResponseBody) GetRootErrorCode() *string {
	return s.RootErrorCode
}

func (s *GetAppTranslateConfigResponseBody) GetRootErrorMsg() *string {
	return s.RootErrorMsg
}

func (s *GetAppTranslateConfigResponseBody) GetSynchro() *bool {
	return s.Synchro
}

func (s *GetAppTranslateConfigResponseBody) SetAccessDeniedDetail(v string) *GetAppTranslateConfigResponseBody {
	s.AccessDeniedDetail = &v
	return s
}

func (s *GetAppTranslateConfigResponseBody) SetAllowRetry(v bool) *GetAppTranslateConfigResponseBody {
	s.AllowRetry = &v
	return s
}

func (s *GetAppTranslateConfigResponseBody) SetAppName(v string) *GetAppTranslateConfigResponseBody {
	s.AppName = &v
	return s
}

func (s *GetAppTranslateConfigResponseBody) SetDynamicCode(v string) *GetAppTranslateConfigResponseBody {
	s.DynamicCode = &v
	return s
}

func (s *GetAppTranslateConfigResponseBody) SetDynamicMessage(v string) *GetAppTranslateConfigResponseBody {
	s.DynamicMessage = &v
	return s
}

func (s *GetAppTranslateConfigResponseBody) SetErrorArgs(v []interface{}) *GetAppTranslateConfigResponseBody {
	s.ErrorArgs = v
	return s
}

func (s *GetAppTranslateConfigResponseBody) SetModule(v *GetAppTranslateConfigResponseBodyModule) *GetAppTranslateConfigResponseBody {
	s.Module = v
	return s
}

func (s *GetAppTranslateConfigResponseBody) SetRequestId(v string) *GetAppTranslateConfigResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetAppTranslateConfigResponseBody) SetRootErrorCode(v string) *GetAppTranslateConfigResponseBody {
	s.RootErrorCode = &v
	return s
}

func (s *GetAppTranslateConfigResponseBody) SetRootErrorMsg(v string) *GetAppTranslateConfigResponseBody {
	s.RootErrorMsg = &v
	return s
}

func (s *GetAppTranslateConfigResponseBody) SetSynchro(v bool) *GetAppTranslateConfigResponseBody {
	s.Synchro = &v
	return s
}

func (s *GetAppTranslateConfigResponseBody) Validate() error {
	if s.Module != nil {
		if err := s.Module.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetAppTranslateConfigResponseBodyModule struct {
	// The translation billing pre-check information.
	Billing *GetAppTranslateConfigResponseBodyModuleBilling `json:"Billing,omitempty" xml:"Billing,omitempty" type:"Struct"`
	// The display mode of the frontend switcher. Valid values: floating, selector, and preset.
	//
	// example:
	//
	// floating
	DisplayMode *string `json:"DisplayMode,omitempty" xml:"DisplayMode,omitempty"`
	// Indicates whether the translation feature is enabled.
	//
	// example:
	//
	// true
	Enabled *bool `json:"Enabled,omitempty" xml:"Enabled,omitempty"`
	// The catalog of supported languages.
	Languages []*GetAppTranslateConfigResponseBodyModuleLanguages `json:"Languages,omitempty" xml:"Languages,omitempty" type:"Repeated"`
	// Specifies whether to skip real-time translation when a crawler user agent (UA) is matched.
	//
	// example:
	//
	// false
	SkipBotTranslate *bool `json:"SkipBotTranslate,omitempty" xml:"SkipBotTranslate,omitempty"`
	// The standard code of the website source language.
	//
	// example:
	//
	// zh-CN
	SourceLanguage *string `json:"SourceLanguage,omitempty" xml:"SourceLanguage,omitempty"`
	// The list of standard codes for enabled target languages.
	TargetLanguages []*string `json:"TargetLanguages,omitempty" xml:"TargetLanguages,omitempty" type:"Repeated"`
	// The target DOM CSS selector when the displayMode is set to selector.
	//
	// example:
	//
	// #lang-switch
	TargetSelector *string `json:"TargetSelector,omitempty" xml:"TargetSelector,omitempty"`
}

func (s GetAppTranslateConfigResponseBodyModule) String() string {
	return dara.Prettify(s)
}

func (s GetAppTranslateConfigResponseBodyModule) GoString() string {
	return s.String()
}

func (s *GetAppTranslateConfigResponseBodyModule) GetBilling() *GetAppTranslateConfigResponseBodyModuleBilling {
	return s.Billing
}

func (s *GetAppTranslateConfigResponseBodyModule) GetDisplayMode() *string {
	return s.DisplayMode
}

func (s *GetAppTranslateConfigResponseBodyModule) GetEnabled() *bool {
	return s.Enabled
}

func (s *GetAppTranslateConfigResponseBodyModule) GetLanguages() []*GetAppTranslateConfigResponseBodyModuleLanguages {
	return s.Languages
}

func (s *GetAppTranslateConfigResponseBodyModule) GetSkipBotTranslate() *bool {
	return s.SkipBotTranslate
}

func (s *GetAppTranslateConfigResponseBodyModule) GetSourceLanguage() *string {
	return s.SourceLanguage
}

func (s *GetAppTranslateConfigResponseBodyModule) GetTargetLanguages() []*string {
	return s.TargetLanguages
}

func (s *GetAppTranslateConfigResponseBodyModule) GetTargetSelector() *string {
	return s.TargetSelector
}

func (s *GetAppTranslateConfigResponseBodyModule) SetBilling(v *GetAppTranslateConfigResponseBodyModuleBilling) *GetAppTranslateConfigResponseBodyModule {
	s.Billing = v
	return s
}

func (s *GetAppTranslateConfigResponseBodyModule) SetDisplayMode(v string) *GetAppTranslateConfigResponseBodyModule {
	s.DisplayMode = &v
	return s
}

func (s *GetAppTranslateConfigResponseBodyModule) SetEnabled(v bool) *GetAppTranslateConfigResponseBodyModule {
	s.Enabled = &v
	return s
}

func (s *GetAppTranslateConfigResponseBodyModule) SetLanguages(v []*GetAppTranslateConfigResponseBodyModuleLanguages) *GetAppTranslateConfigResponseBodyModule {
	s.Languages = v
	return s
}

func (s *GetAppTranslateConfigResponseBodyModule) SetSkipBotTranslate(v bool) *GetAppTranslateConfigResponseBodyModule {
	s.SkipBotTranslate = &v
	return s
}

func (s *GetAppTranslateConfigResponseBodyModule) SetSourceLanguage(v string) *GetAppTranslateConfigResponseBodyModule {
	s.SourceLanguage = &v
	return s
}

func (s *GetAppTranslateConfigResponseBodyModule) SetTargetLanguages(v []*string) *GetAppTranslateConfigResponseBodyModule {
	s.TargetLanguages = v
	return s
}

func (s *GetAppTranslateConfigResponseBodyModule) SetTargetSelector(v string) *GetAppTranslateConfigResponseBodyModule {
	s.TargetSelector = &v
	return s
}

func (s *GetAppTranslateConfigResponseBodyModule) Validate() error {
	if s.Billing != nil {
		if err := s.Billing.Validate(); err != nil {
			return err
		}
	}
	if s.Languages != nil {
		for _, item := range s.Languages {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type GetAppTranslateConfigResponseBodyModuleBilling struct {
	// The maximum number of languages. A value of null indicates no limit.
	//
	// example:
	//
	// 3
	MaxLanguageCount *int32 `json:"MaxLanguageCount,omitempty" xml:"MaxLanguageCount,omitempty"`
	// The billing mode. Valid values: None, PerLanguageInspiration, and PerToken.
	//
	// example:
	//
	// PerToken
	Mode *string `json:"Mode,omitempty" xml:"Mode,omitempty"`
	// Specifies whether actual charges apply to newly enabled and unlocked languages in this request.
	//
	// example:
	//
	// false
	ShouldCharge *bool `json:"ShouldCharge,omitempty" xml:"ShouldCharge,omitempty"`
	// The list of unlocked or exempted language codes.
	UnlockedLanguages []*string `json:"UnlockedLanguages,omitempty" xml:"UnlockedLanguages,omitempty" type:"Repeated"`
}

func (s GetAppTranslateConfigResponseBodyModuleBilling) String() string {
	return dara.Prettify(s)
}

func (s GetAppTranslateConfigResponseBodyModuleBilling) GoString() string {
	return s.String()
}

func (s *GetAppTranslateConfigResponseBodyModuleBilling) GetMaxLanguageCount() *int32 {
	return s.MaxLanguageCount
}

func (s *GetAppTranslateConfigResponseBodyModuleBilling) GetMode() *string {
	return s.Mode
}

func (s *GetAppTranslateConfigResponseBodyModuleBilling) GetShouldCharge() *bool {
	return s.ShouldCharge
}

func (s *GetAppTranslateConfigResponseBodyModuleBilling) GetUnlockedLanguages() []*string {
	return s.UnlockedLanguages
}

func (s *GetAppTranslateConfigResponseBodyModuleBilling) SetMaxLanguageCount(v int32) *GetAppTranslateConfigResponseBodyModuleBilling {
	s.MaxLanguageCount = &v
	return s
}

func (s *GetAppTranslateConfigResponseBodyModuleBilling) SetMode(v string) *GetAppTranslateConfigResponseBodyModuleBilling {
	s.Mode = &v
	return s
}

func (s *GetAppTranslateConfigResponseBodyModuleBilling) SetShouldCharge(v bool) *GetAppTranslateConfigResponseBodyModuleBilling {
	s.ShouldCharge = &v
	return s
}

func (s *GetAppTranslateConfigResponseBodyModuleBilling) SetUnlockedLanguages(v []*string) *GetAppTranslateConfigResponseBodyModuleBilling {
	s.UnlockedLanguages = v
	return s
}

func (s *GetAppTranslateConfigResponseBodyModuleBilling) Validate() error {
	return dara.Validate(s)
}

type GetAppTranslateConfigResponseBodyModuleLanguages struct {
	// The compatible legacy codes or aliases.
	Aliases []*string `json:"Aliases,omitempty" xml:"Aliases,omitempty" type:"Repeated"`
	// The standard BCP-47 language code.
	//
	// example:
	//
	// en-US
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The English name of the language.
	//
	// example:
	//
	// English
	EnglishName *string `json:"EnglishName,omitempty" xml:"EnglishName,omitempty"`
	// Indicates whether the language is commonly used.
	//
	// example:
	//
	// true
	IsCommon *bool `json:"IsCommon,omitempty" xml:"IsCommon,omitempty"`
	// The native name of the language.
	//
	// example:
	//
	// English
	NativeName *string `json:"NativeName,omitempty" xml:"NativeName,omitempty"`
	// The Chinese name of the language.
	//
	// example:
	//
	// 英语
	ZhName *string `json:"ZhName,omitempty" xml:"ZhName,omitempty"`
}

func (s GetAppTranslateConfigResponseBodyModuleLanguages) String() string {
	return dara.Prettify(s)
}

func (s GetAppTranslateConfigResponseBodyModuleLanguages) GoString() string {
	return s.String()
}

func (s *GetAppTranslateConfigResponseBodyModuleLanguages) GetAliases() []*string {
	return s.Aliases
}

func (s *GetAppTranslateConfigResponseBodyModuleLanguages) GetCode() *string {
	return s.Code
}

func (s *GetAppTranslateConfigResponseBodyModuleLanguages) GetEnglishName() *string {
	return s.EnglishName
}

func (s *GetAppTranslateConfigResponseBodyModuleLanguages) GetIsCommon() *bool {
	return s.IsCommon
}

func (s *GetAppTranslateConfigResponseBodyModuleLanguages) GetNativeName() *string {
	return s.NativeName
}

func (s *GetAppTranslateConfigResponseBodyModuleLanguages) GetZhName() *string {
	return s.ZhName
}

func (s *GetAppTranslateConfigResponseBodyModuleLanguages) SetAliases(v []*string) *GetAppTranslateConfigResponseBodyModuleLanguages {
	s.Aliases = v
	return s
}

func (s *GetAppTranslateConfigResponseBodyModuleLanguages) SetCode(v string) *GetAppTranslateConfigResponseBodyModuleLanguages {
	s.Code = &v
	return s
}

func (s *GetAppTranslateConfigResponseBodyModuleLanguages) SetEnglishName(v string) *GetAppTranslateConfigResponseBodyModuleLanguages {
	s.EnglishName = &v
	return s
}

func (s *GetAppTranslateConfigResponseBodyModuleLanguages) SetIsCommon(v bool) *GetAppTranslateConfigResponseBodyModuleLanguages {
	s.IsCommon = &v
	return s
}

func (s *GetAppTranslateConfigResponseBodyModuleLanguages) SetNativeName(v string) *GetAppTranslateConfigResponseBodyModuleLanguages {
	s.NativeName = &v
	return s
}

func (s *GetAppTranslateConfigResponseBodyModuleLanguages) SetZhName(v string) *GetAppTranslateConfigResponseBodyModuleLanguages {
	s.ZhName = &v
	return s
}

func (s *GetAppTranslateConfigResponseBodyModuleLanguages) Validate() error {
	return dara.Validate(s)
}
