// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSubmitSmarttagJobRequest interface {
	dara.Model
	String() string
	GoString() string
	SetContent(v string) *SubmitSmarttagJobRequest
	GetContent() *string
	SetContentAddr(v string) *SubmitSmarttagJobRequest
	GetContentAddr() *string
	SetContentType(v string) *SubmitSmarttagJobRequest
	GetContentType() *string
	SetInput(v *SubmitSmarttagJobRequestInput) *SubmitSmarttagJobRequest
	GetInput() *SubmitSmarttagJobRequestInput
	SetNotifyUrl(v string) *SubmitSmarttagJobRequest
	GetNotifyUrl() *string
	SetParams(v string) *SubmitSmarttagJobRequest
	GetParams() *string
	SetScheduleConfig(v *SubmitSmarttagJobRequestScheduleConfig) *SubmitSmarttagJobRequest
	GetScheduleConfig() *SubmitSmarttagJobRequestScheduleConfig
	SetTemplateConfig(v string) *SubmitSmarttagJobRequest
	GetTemplateConfig() *string
	SetTemplateId(v string) *SubmitSmarttagJobRequest
	GetTemplateId() *string
	SetTitle(v string) *SubmitSmarttagJobRequest
	GetTitle() *string
	SetUserData(v string) *SubmitSmarttagJobRequest
	GetUserData() *string
}

type SubmitSmarttagJobRequest struct {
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
	Input *SubmitSmarttagJobRequestInput `json:"Input,omitempty" xml:"Input,omitempty" type:"Struct"`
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
	ScheduleConfig *SubmitSmarttagJobRequestScheduleConfig `json:"ScheduleConfig,omitempty" xml:"ScheduleConfig,omitempty" type:"Struct"`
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

func (s SubmitSmarttagJobRequest) String() string {
	return dara.Prettify(s)
}

func (s SubmitSmarttagJobRequest) GoString() string {
	return s.String()
}

func (s *SubmitSmarttagJobRequest) GetContent() *string {
	return s.Content
}

func (s *SubmitSmarttagJobRequest) GetContentAddr() *string {
	return s.ContentAddr
}

func (s *SubmitSmarttagJobRequest) GetContentType() *string {
	return s.ContentType
}

func (s *SubmitSmarttagJobRequest) GetInput() *SubmitSmarttagJobRequestInput {
	return s.Input
}

func (s *SubmitSmarttagJobRequest) GetNotifyUrl() *string {
	return s.NotifyUrl
}

func (s *SubmitSmarttagJobRequest) GetParams() *string {
	return s.Params
}

func (s *SubmitSmarttagJobRequest) GetScheduleConfig() *SubmitSmarttagJobRequestScheduleConfig {
	return s.ScheduleConfig
}

func (s *SubmitSmarttagJobRequest) GetTemplateConfig() *string {
	return s.TemplateConfig
}

func (s *SubmitSmarttagJobRequest) GetTemplateId() *string {
	return s.TemplateId
}

func (s *SubmitSmarttagJobRequest) GetTitle() *string {
	return s.Title
}

func (s *SubmitSmarttagJobRequest) GetUserData() *string {
	return s.UserData
}

func (s *SubmitSmarttagJobRequest) SetContent(v string) *SubmitSmarttagJobRequest {
	s.Content = &v
	return s
}

func (s *SubmitSmarttagJobRequest) SetContentAddr(v string) *SubmitSmarttagJobRequest {
	s.ContentAddr = &v
	return s
}

func (s *SubmitSmarttagJobRequest) SetContentType(v string) *SubmitSmarttagJobRequest {
	s.ContentType = &v
	return s
}

func (s *SubmitSmarttagJobRequest) SetInput(v *SubmitSmarttagJobRequestInput) *SubmitSmarttagJobRequest {
	s.Input = v
	return s
}

func (s *SubmitSmarttagJobRequest) SetNotifyUrl(v string) *SubmitSmarttagJobRequest {
	s.NotifyUrl = &v
	return s
}

func (s *SubmitSmarttagJobRequest) SetParams(v string) *SubmitSmarttagJobRequest {
	s.Params = &v
	return s
}

func (s *SubmitSmarttagJobRequest) SetScheduleConfig(v *SubmitSmarttagJobRequestScheduleConfig) *SubmitSmarttagJobRequest {
	s.ScheduleConfig = v
	return s
}

func (s *SubmitSmarttagJobRequest) SetTemplateConfig(v string) *SubmitSmarttagJobRequest {
	s.TemplateConfig = &v
	return s
}

func (s *SubmitSmarttagJobRequest) SetTemplateId(v string) *SubmitSmarttagJobRequest {
	s.TemplateId = &v
	return s
}

func (s *SubmitSmarttagJobRequest) SetTitle(v string) *SubmitSmarttagJobRequest {
	s.Title = &v
	return s
}

func (s *SubmitSmarttagJobRequest) SetUserData(v string) *SubmitSmarttagJobRequest {
	s.UserData = &v
	return s
}

func (s *SubmitSmarttagJobRequest) Validate() error {
	if s.Input != nil {
		if err := s.Input.Validate(); err != nil {
			return err
		}
	}
	if s.ScheduleConfig != nil {
		if err := s.ScheduleConfig.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type SubmitSmarttagJobRequestInput struct {
	// - If the Type parameter is set to OSS, specify the OSS address. Example: OSS://test-bucket/video/202208/test.mp4.
	//
	// - If the Type parameter is set to Media, specify the media ID. Example: c5c62d8f0361337cab312dce8e77dc6d.
	//
	// - If the Type parameter is set to URL, specify the HTTP URL. Example: https://zc-test.oss-cn-shanghai.aliyuncs.com/test/unknowFace.mp4.
	//
	// example:
	//
	// c5c62d8f0361337cab312dce8e77dc6d
	Media *string `json:"Media,omitempty" xml:"Media,omitempty"`
	// The media type. Valid values:
	//
	// - OSS
	//
	// - Media
	//
	// - URL
	//
	// example:
	//
	// Media
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s SubmitSmarttagJobRequestInput) String() string {
	return dara.Prettify(s)
}

func (s SubmitSmarttagJobRequestInput) GoString() string {
	return s.String()
}

func (s *SubmitSmarttagJobRequestInput) GetMedia() *string {
	return s.Media
}

func (s *SubmitSmarttagJobRequestInput) GetType() *string {
	return s.Type
}

func (s *SubmitSmarttagJobRequestInput) SetMedia(v string) *SubmitSmarttagJobRequestInput {
	s.Media = &v
	return s
}

func (s *SubmitSmarttagJobRequestInput) SetType(v string) *SubmitSmarttagJobRequestInput {
	s.Type = &v
	return s
}

func (s *SubmitSmarttagJobRequestInput) Validate() error {
	return dara.Validate(s)
}

type SubmitSmarttagJobRequestScheduleConfig struct {
	// The ID of the pipeline, which is used to distinguish business scenarios and bind message notifications.
	//
	// If this parameter is not configured, the default pipeline is used. The default concurrency of the default pipeline is 2. To increase the concurrency, submit a ticket.
	//
	// example:
	//
	// acdbfe4323bcfdae
	PipelineId *string `json:"PipelineId,omitempty" xml:"PipelineId,omitempty"`
	// The priority. This parameter is not implemented. You can leave it empty or specify an arbitrary value.
	//
	// example:
	//
	// 4
	Priority *string `json:"Priority,omitempty" xml:"Priority,omitempty"`
}

func (s SubmitSmarttagJobRequestScheduleConfig) String() string {
	return dara.Prettify(s)
}

func (s SubmitSmarttagJobRequestScheduleConfig) GoString() string {
	return s.String()
}

func (s *SubmitSmarttagJobRequestScheduleConfig) GetPipelineId() *string {
	return s.PipelineId
}

func (s *SubmitSmarttagJobRequestScheduleConfig) GetPriority() *string {
	return s.Priority
}

func (s *SubmitSmarttagJobRequestScheduleConfig) SetPipelineId(v string) *SubmitSmarttagJobRequestScheduleConfig {
	s.PipelineId = &v
	return s
}

func (s *SubmitSmarttagJobRequestScheduleConfig) SetPriority(v string) *SubmitSmarttagJobRequestScheduleConfig {
	s.Priority = &v
	return s
}

func (s *SubmitSmarttagJobRequestScheduleConfig) Validate() error {
	return dara.Validate(s)
}
