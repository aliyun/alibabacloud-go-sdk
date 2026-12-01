// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSubmitSmarttagJobShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetContent(v string) *SubmitSmarttagJobShrinkRequest
	GetContent() *string
	SetContentAddr(v string) *SubmitSmarttagJobShrinkRequest
	GetContentAddr() *string
	SetContentType(v string) *SubmitSmarttagJobShrinkRequest
	GetContentType() *string
	SetInputShrink(v string) *SubmitSmarttagJobShrinkRequest
	GetInputShrink() *string
	SetNotifyUrl(v string) *SubmitSmarttagJobShrinkRequest
	GetNotifyUrl() *string
	SetParams(v string) *SubmitSmarttagJobShrinkRequest
	GetParams() *string
	SetScheduleConfigShrink(v string) *SubmitSmarttagJobShrinkRequest
	GetScheduleConfigShrink() *string
	SetTemplateConfig(v string) *SubmitSmarttagJobShrinkRequest
	GetTemplateConfig() *string
	SetTemplateId(v string) *SubmitSmarttagJobShrinkRequest
	GetTemplateId() *string
	SetTitle(v string) *SubmitSmarttagJobShrinkRequest
	GetTitle() *string
	SetUserData(v string) *SubmitSmarttagJobShrinkRequest
	GetUserData() *string
}

type SubmitSmarttagJobShrinkRequest struct {
	// The description of the video content. It supports Chinese characters, English letters, digits, and hyphens (-). It cannot start with a special character and can be up to 1 KB in length.
	//
	// example:
	//
	// example content ****
	Content *string `json:"Content,omitempty" xml:"Content,omitempty"`
	// **[Deprecated]*	- This parameter is deprecated.
	//
	// example:
	//
	// This parameter is deprecated
	ContentAddr *string `json:"ContentAddr,omitempty" xml:"ContentAddr,omitempty"`
	// **[Deprecated]*	- This parameter is deprecated.
	//
	// example:
	//
	// This parameter is deprecated
	ContentType *string `json:"ContentType,omitempty" xml:"ContentType,omitempty"`
	// input
	InputShrink *string `json:"Input,omitempty" xml:"Input,omitempty"`
	// The callback URL. Only HTTP and HTTPS are supported.
	//
	// example:
	//
	// https://example.com/endpoint/aliyun/ai?id=76401125000***
	NotifyUrl *string `json:"NotifyUrl,omitempty" xml:"NotifyUrl,omitempty"`
	// The additional request parameters, represented as a JSON string. Example: {"needAsrData":true, "needOcrData":false}. Field descriptions:
	//
	// - needAsrData: a Boolean value that specifies whether to include the original ASR results in the analysis results. Default value: false. Set the value to true to include the original ASR results.
	//
	// - needOcrData: a Boolean value that specifies whether to include the original OCR results in the analysis results. Default value: false. Set the value to true to include the original OCR results.
	//
	// - needMetaData: a Boolean value that specifies whether to include metadata in the analysis results. Default value: false. Set the value to true to include metadata.
	//
	// - nlpParams: a JSON object that specifies the input parameters for the NLP operator. Default value: empty (the NLP operator is not used). For more information, see the supplementary description of request parameters below.
	//
	// example:
	//
	// {"needAsrData":true, "needOcrData":false, "nlpParams":{"sourceLanguage":"cn"}}
	Params *string `json:"Params,omitempty" xml:"Params,omitempty"`
	// scheduleConfig
	ScheduleConfigShrink *string `json:"ScheduleConfig,omitempty" xml:"ScheduleConfig,omitempty"`
	// The template parameters that are dynamically passed when the job is started. These parameters are used to temporarily override or supplement the configured parameters in the template specified by TemplateId. The server merges these parameters with the original template parameters by field to generate the final template configuration for the current job, and validates the configuration before execution.
	//
	// - Merge rules:
	//
	// 1. If a field already exists in the template, the value provided by the caller overrides the template value (caller takes precedence).
	//
	// 2. If a field does not exist in the template, it is appended as a new field.
	//
	// - Supported dynamic fields:
	//
	// 1. FaceCategoryIds: the list of face library IDs that participate in recognition (separated by commas, which can include system library IDs and custom library IDs).
	//
	// - Precautions:
	//
	// This configuration affects only the execution of the current job and does not modify the template itself.
	//
	// example:
	//
	// {"FaceCategoryIds":"custom_face_lib1"}
	TemplateConfig *string `json:"TemplateConfig,omitempty" xml:"TemplateConfig,omitempty"`
	// The ID of the template that is used to specify the analysis algorithm.
	//
	// example:
	//
	// 39f8e0bc005e4f309379701645f4
	TemplateId *string `json:"TemplateId,omitempty" xml:"TemplateId,omitempty"`
	// The video title. It supports Chinese characters, English letters, digits, and hyphens (-). It cannot start with a special character and can be up to 256 bytes in length.
	//
	// example:
	//
	// example-title-****
	Title *string `json:"Title,omitempty" xml:"Title,omitempty"`
	// The custom data that is returned in an MNS callback. It can be up to 1 KB in length. For more information about how to configure an MNS callback queue, see the relevant documentation.
	//
	// example:
	//
	// {“a”:"test"}
	UserData *string `json:"UserData,omitempty" xml:"UserData,omitempty"`
}

func (s SubmitSmarttagJobShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s SubmitSmarttagJobShrinkRequest) GoString() string {
	return s.String()
}

func (s *SubmitSmarttagJobShrinkRequest) GetContent() *string {
	return s.Content
}

func (s *SubmitSmarttagJobShrinkRequest) GetContentAddr() *string {
	return s.ContentAddr
}

func (s *SubmitSmarttagJobShrinkRequest) GetContentType() *string {
	return s.ContentType
}

func (s *SubmitSmarttagJobShrinkRequest) GetInputShrink() *string {
	return s.InputShrink
}

func (s *SubmitSmarttagJobShrinkRequest) GetNotifyUrl() *string {
	return s.NotifyUrl
}

func (s *SubmitSmarttagJobShrinkRequest) GetParams() *string {
	return s.Params
}

func (s *SubmitSmarttagJobShrinkRequest) GetScheduleConfigShrink() *string {
	return s.ScheduleConfigShrink
}

func (s *SubmitSmarttagJobShrinkRequest) GetTemplateConfig() *string {
	return s.TemplateConfig
}

func (s *SubmitSmarttagJobShrinkRequest) GetTemplateId() *string {
	return s.TemplateId
}

func (s *SubmitSmarttagJobShrinkRequest) GetTitle() *string {
	return s.Title
}

func (s *SubmitSmarttagJobShrinkRequest) GetUserData() *string {
	return s.UserData
}

func (s *SubmitSmarttagJobShrinkRequest) SetContent(v string) *SubmitSmarttagJobShrinkRequest {
	s.Content = &v
	return s
}

func (s *SubmitSmarttagJobShrinkRequest) SetContentAddr(v string) *SubmitSmarttagJobShrinkRequest {
	s.ContentAddr = &v
	return s
}

func (s *SubmitSmarttagJobShrinkRequest) SetContentType(v string) *SubmitSmarttagJobShrinkRequest {
	s.ContentType = &v
	return s
}

func (s *SubmitSmarttagJobShrinkRequest) SetInputShrink(v string) *SubmitSmarttagJobShrinkRequest {
	s.InputShrink = &v
	return s
}

func (s *SubmitSmarttagJobShrinkRequest) SetNotifyUrl(v string) *SubmitSmarttagJobShrinkRequest {
	s.NotifyUrl = &v
	return s
}

func (s *SubmitSmarttagJobShrinkRequest) SetParams(v string) *SubmitSmarttagJobShrinkRequest {
	s.Params = &v
	return s
}

func (s *SubmitSmarttagJobShrinkRequest) SetScheduleConfigShrink(v string) *SubmitSmarttagJobShrinkRequest {
	s.ScheduleConfigShrink = &v
	return s
}

func (s *SubmitSmarttagJobShrinkRequest) SetTemplateConfig(v string) *SubmitSmarttagJobShrinkRequest {
	s.TemplateConfig = &v
	return s
}

func (s *SubmitSmarttagJobShrinkRequest) SetTemplateId(v string) *SubmitSmarttagJobShrinkRequest {
	s.TemplateId = &v
	return s
}

func (s *SubmitSmarttagJobShrinkRequest) SetTitle(v string) *SubmitSmarttagJobShrinkRequest {
	s.Title = &v
	return s
}

func (s *SubmitSmarttagJobShrinkRequest) SetUserData(v string) *SubmitSmarttagJobShrinkRequest {
	s.UserData = &v
	return s
}

func (s *SubmitSmarttagJobShrinkRequest) Validate() error {
	return dara.Validate(s)
}
