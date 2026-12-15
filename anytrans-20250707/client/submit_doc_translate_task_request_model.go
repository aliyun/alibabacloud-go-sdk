// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSubmitDocTranslateTaskRequest interface {
	dara.Model
	String() string
	GoString() string
	SetExt(v *SubmitDocTranslateTaskRequestExt) *SubmitDocTranslateTaskRequest
	GetExt() *SubmitDocTranslateTaskRequestExt
	SetFormat(v string) *SubmitDocTranslateTaskRequest
	GetFormat() *string
	SetScene(v string) *SubmitDocTranslateTaskRequest
	GetScene() *string
	SetSourceLanguage(v string) *SubmitDocTranslateTaskRequest
	GetSourceLanguage() *string
	SetTargetLanguage(v string) *SubmitDocTranslateTaskRequest
	GetTargetLanguage() *string
	SetText(v string) *SubmitDocTranslateTaskRequest
	GetText() *string
	SetWorkspaceId(v string) *SubmitDocTranslateTaskRequest
	GetWorkspaceId() *string
}

type SubmitDocTranslateTaskRequest struct {
	// The extended parameters that control the translation feature.
	Ext *SubmitDocTranslateTaskRequestExt `json:"ext,omitempty" xml:"ext,omitempty" type:"Struct"`
	// The translation format.
	//
	// example:
	//
	// text
	Format *string `json:"format,omitempty" xml:"format,omitempty"`
	// The translation model.
	//
	// This parameter is required.
	//
	// example:
	//
	// mt-flash
	Scene *string `json:"scene,omitempty" xml:"scene,omitempty"`
	// The source language.
	//
	// This parameter is required.
	//
	// example:
	//
	// zh
	SourceLanguage *string `json:"sourceLanguage,omitempty" xml:"sourceLanguage,omitempty"`
	// The target language.
	//
	// example:
	//
	// en
	TargetLanguage *string `json:"targetLanguage,omitempty" xml:"targetLanguage,omitempty"`
	// The URL of the file to be translated.
	//
	// This parameter is required.
	//
	// example:
	//
	// https://xxx-hangzhou.aliyuncs.com/docs/tmp/%E6%A0%B7%E4%BE%8B_%E6%97%A0%E5%9B%BE.pdf
	Text *string `json:"text,omitempty" xml:"text,omitempty"`
	// The ID of the Model Studio workspace used for the current request.
	//
	// This parameter is required.
	//
	// example:
	//
	// llm-kqtrcpdee4xm29xc
	WorkspaceId *string `json:"workspaceId,omitempty" xml:"workspaceId,omitempty"`
}

func (s SubmitDocTranslateTaskRequest) String() string {
	return dara.Prettify(s)
}

func (s SubmitDocTranslateTaskRequest) GoString() string {
	return s.String()
}

func (s *SubmitDocTranslateTaskRequest) GetExt() *SubmitDocTranslateTaskRequestExt {
	return s.Ext
}

func (s *SubmitDocTranslateTaskRequest) GetFormat() *string {
	return s.Format
}

func (s *SubmitDocTranslateTaskRequest) GetScene() *string {
	return s.Scene
}

func (s *SubmitDocTranslateTaskRequest) GetSourceLanguage() *string {
	return s.SourceLanguage
}

func (s *SubmitDocTranslateTaskRequest) GetTargetLanguage() *string {
	return s.TargetLanguage
}

func (s *SubmitDocTranslateTaskRequest) GetText() *string {
	return s.Text
}

func (s *SubmitDocTranslateTaskRequest) GetWorkspaceId() *string {
	return s.WorkspaceId
}

func (s *SubmitDocTranslateTaskRequest) SetExt(v *SubmitDocTranslateTaskRequestExt) *SubmitDocTranslateTaskRequest {
	s.Ext = v
	return s
}

func (s *SubmitDocTranslateTaskRequest) SetFormat(v string) *SubmitDocTranslateTaskRequest {
	s.Format = &v
	return s
}

func (s *SubmitDocTranslateTaskRequest) SetScene(v string) *SubmitDocTranslateTaskRequest {
	s.Scene = &v
	return s
}

func (s *SubmitDocTranslateTaskRequest) SetSourceLanguage(v string) *SubmitDocTranslateTaskRequest {
	s.SourceLanguage = &v
	return s
}

func (s *SubmitDocTranslateTaskRequest) SetTargetLanguage(v string) *SubmitDocTranslateTaskRequest {
	s.TargetLanguage = &v
	return s
}

func (s *SubmitDocTranslateTaskRequest) SetText(v string) *SubmitDocTranslateTaskRequest {
	s.Text = &v
	return s
}

func (s *SubmitDocTranslateTaskRequest) SetWorkspaceId(v string) *SubmitDocTranslateTaskRequest {
	s.WorkspaceId = &v
	return s
}

func (s *SubmitDocTranslateTaskRequest) Validate() error {
	if s.Ext != nil {
		if err := s.Ext.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type SubmitDocTranslateTaskRequestExt struct {
	// The translation behavior configuration.
	Config *SubmitDocTranslateTaskRequestExtConfig `json:"config,omitempty" xml:"config,omitempty" type:"Struct"`
	// The domain style prompt, which makes the translation conform to the expression characteristics of a specific domain.
	//
	// example:
	//
	// This text comes from a rigorous academic paper. Please provide a translation that complies with academic standards.
	DomainHint *string `json:"domainHint,omitempty" xml:"domainHint,omitempty"`
	// The extension parameter settings (bizUserId: the user ID at the business level, used to distinguish different business users and implement user-isolated glossary intervention without mutual interference. bizType: the business scenario type or identity, used to distinguish different scenarios and implement scenario-isolated glossary intervention without mutual interference).
	//
	// example:
	//
	// {"bizUserld":"123456","bizType":session"}
	ParamMap interface{} `json:"paramMap,omitempty" xml:"paramMap,omitempty"`
	// The translation terminology library.
	Terminologies []*SubmitDocTranslateTaskRequestExtTerminologies `json:"terminologies,omitempty" xml:"terminologies,omitempty" type:"Repeated"`
	// The custom pass-through data defined by the user. The translation service does not process the data and returns it as is. This is used for scenarios such as instrumentation.
	//
	// example:
	//
	// {"traceId":"trace_123456"}
	TrackingData *string `json:"trackingData,omitempty" xml:"trackingData,omitempty"`
}

func (s SubmitDocTranslateTaskRequestExt) String() string {
	return dara.Prettify(s)
}

func (s SubmitDocTranslateTaskRequestExt) GoString() string {
	return s.String()
}

func (s *SubmitDocTranslateTaskRequestExt) GetConfig() *SubmitDocTranslateTaskRequestExtConfig {
	return s.Config
}

func (s *SubmitDocTranslateTaskRequestExt) GetDomainHint() *string {
	return s.DomainHint
}

func (s *SubmitDocTranslateTaskRequestExt) GetParamMap() interface{} {
	return s.ParamMap
}

func (s *SubmitDocTranslateTaskRequestExt) GetTerminologies() []*SubmitDocTranslateTaskRequestExtTerminologies {
	return s.Terminologies
}

func (s *SubmitDocTranslateTaskRequestExt) GetTrackingData() *string {
	return s.TrackingData
}

func (s *SubmitDocTranslateTaskRequestExt) SetConfig(v *SubmitDocTranslateTaskRequestExtConfig) *SubmitDocTranslateTaskRequestExt {
	s.Config = v
	return s
}

func (s *SubmitDocTranslateTaskRequestExt) SetDomainHint(v string) *SubmitDocTranslateTaskRequestExt {
	s.DomainHint = &v
	return s
}

func (s *SubmitDocTranslateTaskRequestExt) SetParamMap(v interface{}) *SubmitDocTranslateTaskRequestExt {
	s.ParamMap = v
	return s
}

func (s *SubmitDocTranslateTaskRequestExt) SetTerminologies(v []*SubmitDocTranslateTaskRequestExtTerminologies) *SubmitDocTranslateTaskRequestExt {
	s.Terminologies = v
	return s
}

func (s *SubmitDocTranslateTaskRequestExt) SetTrackingData(v string) *SubmitDocTranslateTaskRequestExt {
	s.TrackingData = &v
	return s
}

func (s *SubmitDocTranslateTaskRequestExt) Validate() error {
	if s.Config != nil {
		if err := s.Config.Validate(); err != nil {
			return err
		}
	}
	if s.Terminologies != nil {
		for _, item := range s.Terminologies {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type SubmitDocTranslateTaskRequestExtConfig struct {
	// Specifies whether to display the document translation results bilingually.
	//
	// example:
	//
	// false
	IsBilingual *bool `json:"isBilingual,omitempty" xml:"isBilingual,omitempty"`
	// Specifies whether to translate images in the PDF document.
	//
	// example:
	//
	// false
	SkipImgTrans *bool `json:"skipImgTrans,omitempty" xml:"skipImgTrans,omitempty"`
}

func (s SubmitDocTranslateTaskRequestExtConfig) String() string {
	return dara.Prettify(s)
}

func (s SubmitDocTranslateTaskRequestExtConfig) GoString() string {
	return s.String()
}

func (s *SubmitDocTranslateTaskRequestExtConfig) GetIsBilingual() *bool {
	return s.IsBilingual
}

func (s *SubmitDocTranslateTaskRequestExtConfig) GetSkipImgTrans() *bool {
	return s.SkipImgTrans
}

func (s *SubmitDocTranslateTaskRequestExtConfig) SetIsBilingual(v bool) *SubmitDocTranslateTaskRequestExtConfig {
	s.IsBilingual = &v
	return s
}

func (s *SubmitDocTranslateTaskRequestExtConfig) SetSkipImgTrans(v bool) *SubmitDocTranslateTaskRequestExtConfig {
	s.SkipImgTrans = &v
	return s
}

func (s *SubmitDocTranslateTaskRequestExtConfig) Validate() error {
	return dara.Validate(s)
}

type SubmitDocTranslateTaskRequestExtTerminologies struct {
	// The source text.
	//
	// example:
	//
	// Machine learning
	Src *string `json:"src,omitempty" xml:"src,omitempty"`
	// The translated text after intervention.
	//
	// example:
	//
	// ML
	Tgt *string `json:"tgt,omitempty" xml:"tgt,omitempty"`
}

func (s SubmitDocTranslateTaskRequestExtTerminologies) String() string {
	return dara.Prettify(s)
}

func (s SubmitDocTranslateTaskRequestExtTerminologies) GoString() string {
	return s.String()
}

func (s *SubmitDocTranslateTaskRequestExtTerminologies) GetSrc() *string {
	return s.Src
}

func (s *SubmitDocTranslateTaskRequestExtTerminologies) GetTgt() *string {
	return s.Tgt
}

func (s *SubmitDocTranslateTaskRequestExtTerminologies) SetSrc(v string) *SubmitDocTranslateTaskRequestExtTerminologies {
	s.Src = &v
	return s
}

func (s *SubmitDocTranslateTaskRequestExtTerminologies) SetTgt(v string) *SubmitDocTranslateTaskRequestExtTerminologies {
	s.Tgt = &v
	return s
}

func (s *SubmitDocTranslateTaskRequestExtTerminologies) Validate() error {
	return dara.Validate(s)
}
