// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSubmitAIMediaAuditJobRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCensorProvider(v string) *SubmitAIMediaAuditJobRequest
	GetCensorProvider() *string
	SetMediaAuditConfiguration(v string) *SubmitAIMediaAuditJobRequest
	GetMediaAuditConfiguration() *string
	SetMediaId(v string) *SubmitAIMediaAuditJobRequest
	GetMediaId() *string
	SetMediaType(v string) *SubmitAIMediaAuditJobRequest
	GetMediaType() *string
	SetServiceParameters(v string) *SubmitAIMediaAuditJobRequest
	GetServiceParameters() *string
	SetTemplateId(v string) *SubmitAIMediaAuditJobRequest
	GetTemplateId() *string
	SetUserData(v string) *SubmitAIMediaAuditJobRequest
	GetUserData() *string
	SetVideoService(v string) *SubmitAIMediaAuditJobRequest
	GetVideoService() *string
	SetVoiceService(v string) *SubmitAIMediaAuditJobRequest
	GetVoiceService() *string
}

type SubmitAIMediaAuditJobRequest struct {
	// The review engine. If this parameter is not specified, MTS review is used. If you set this parameter to `GreenEnhanced`, Alibaba Cloud Content Moderation Enhanced Edition is used.
	//
	// example:
	//
	// GreenEnhanced
	CensorProvider *string `json:"CensorProvider,omitempty" xml:"CensorProvider,omitempty"`
	// The configuration information of the review job.
	//
	// - For other configuration items of the review job, only the ResourceType field is currently supported. This field is used to control the media file type, and you can adjust the review standards and rules for this type.
	//
	// - To adjust the review standards and rules for ResourceType, submit a ticket for technical support. For more information about how to submit a ticket, refer to [Contact us](https://help.aliyun.com/document_detail/464625.html).
	//
	// - ResourceType usage instructions: Only letters, digits, and underscores (_) are allowed.
	//
	// example:
	//
	// {"ResourceType":"****_movie"}
	MediaAuditConfiguration *string `json:"MediaAuditConfiguration,omitempty" xml:"MediaAuditConfiguration,omitempty"`
	// The audio or video ID. You can log on to the [ApsaraVideo VOD console](https://vod.console.aliyun.com) and choose **Review Management*	- > **Video Review*	- to view the audio or video ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// fe028d09441afffb138cd7ee****
	MediaId *string `json:"MediaId,omitempty" xml:"MediaId,omitempty"`
	// The media type. Currently, only **video*	- is supported.
	//
	// example:
	//
	// video
	MediaType *string `json:"MediaType,omitempty" xml:"MediaType,omitempty"`
	// The custom review parameters passed to Alibaba Cloud Content Moderation Enhanced Edition. The value is a JSON string. You can use `dataId` to mark the business data to be reviewed. The system automatically populates file addresses such as `url` and `imageUrl`, and overwrites the passed values with the same names. If JSON parsing fails, the system ignores this parameter. For available fields, refer to the documentation of the selected review service.
	//
	// example:
	//
	// {"dataId":"media-audit-001"}
	ServiceParameters *string `json:"ServiceParameters,omitempty" xml:"ServiceParameters,omitempty"`
	// The ID of the AI template. You can obtain the ID by using one of the following methods:
	//
	// - When you call the [Add an AI template](https://help.aliyun.com/document_detail/102930.html) operation to add an AI template, the AI template ID is the value of the TemplateId response parameter.
	//
	// - After the AI template is added, you can call the [Query AI templates](https://help.aliyun.com/document_detail/102936.html) operation to query the AI template ID, which is the value of the TemplateId response parameter.
	//
	// > If you do not specify an AI template ID, the default AI template ID for automated review is used.
	//
	// example:
	//
	// a07a7f7d7d10eb9fd999e56ecc****
	TemplateId *string `json:"TemplateId,omitempty" xml:"TemplateId,omitempty"`
	// The custom settings. The value is a JSON string that supports settings such as message callbacks. For more information, refer to [UserData](https://help.aliyun.com/document_detail/86952.html).
	//
	// > To use message callbacks in this parameter, you must configure an HTTP callback URL and select the corresponding callback event types in the console. Otherwise, the callback settings do not take effect. For more information about how to configure HTTP callbacks in the console, refer to [Callback settings](https://help.aliyun.com/document_detail/86071.html).
	//
	// example:
	//
	// {"MessageCallback":{"CallbackURL":"http://test.test.com"},"Extend":{"localId":"xxx","test":"www"}}
	UserData *string `json:"UserData,omitempty" xml:"UserData,omitempty"`
	// The name of the video review service when you use Alibaba Cloud Content Moderation Enhanced Edition for review. Default value: `videoDetection`. You can specify other supported service names.
	//
	// example:
	//
	// videoDetection
	VideoService *string `json:"VideoService,omitempty" xml:"VideoService,omitempty"`
	// The name of the audio review service when you use Alibaba Cloud Content Moderation Enhanced Edition for review. Default value: `audio_media_detection`. You can specify other supported service names.
	//
	// example:
	//
	// audio_media_detection
	VoiceService *string `json:"VoiceService,omitempty" xml:"VoiceService,omitempty"`
}

func (s SubmitAIMediaAuditJobRequest) String() string {
	return dara.Prettify(s)
}

func (s SubmitAIMediaAuditJobRequest) GoString() string {
	return s.String()
}

func (s *SubmitAIMediaAuditJobRequest) GetCensorProvider() *string {
	return s.CensorProvider
}

func (s *SubmitAIMediaAuditJobRequest) GetMediaAuditConfiguration() *string {
	return s.MediaAuditConfiguration
}

func (s *SubmitAIMediaAuditJobRequest) GetMediaId() *string {
	return s.MediaId
}

func (s *SubmitAIMediaAuditJobRequest) GetMediaType() *string {
	return s.MediaType
}

func (s *SubmitAIMediaAuditJobRequest) GetServiceParameters() *string {
	return s.ServiceParameters
}

func (s *SubmitAIMediaAuditJobRequest) GetTemplateId() *string {
	return s.TemplateId
}

func (s *SubmitAIMediaAuditJobRequest) GetUserData() *string {
	return s.UserData
}

func (s *SubmitAIMediaAuditJobRequest) GetVideoService() *string {
	return s.VideoService
}

func (s *SubmitAIMediaAuditJobRequest) GetVoiceService() *string {
	return s.VoiceService
}

func (s *SubmitAIMediaAuditJobRequest) SetCensorProvider(v string) *SubmitAIMediaAuditJobRequest {
	s.CensorProvider = &v
	return s
}

func (s *SubmitAIMediaAuditJobRequest) SetMediaAuditConfiguration(v string) *SubmitAIMediaAuditJobRequest {
	s.MediaAuditConfiguration = &v
	return s
}

func (s *SubmitAIMediaAuditJobRequest) SetMediaId(v string) *SubmitAIMediaAuditJobRequest {
	s.MediaId = &v
	return s
}

func (s *SubmitAIMediaAuditJobRequest) SetMediaType(v string) *SubmitAIMediaAuditJobRequest {
	s.MediaType = &v
	return s
}

func (s *SubmitAIMediaAuditJobRequest) SetServiceParameters(v string) *SubmitAIMediaAuditJobRequest {
	s.ServiceParameters = &v
	return s
}

func (s *SubmitAIMediaAuditJobRequest) SetTemplateId(v string) *SubmitAIMediaAuditJobRequest {
	s.TemplateId = &v
	return s
}

func (s *SubmitAIMediaAuditJobRequest) SetUserData(v string) *SubmitAIMediaAuditJobRequest {
	s.UserData = &v
	return s
}

func (s *SubmitAIMediaAuditJobRequest) SetVideoService(v string) *SubmitAIMediaAuditJobRequest {
	s.VideoService = &v
	return s
}

func (s *SubmitAIMediaAuditJobRequest) SetVoiceService(v string) *SubmitAIMediaAuditJobRequest {
	s.VoiceService = &v
	return s
}

func (s *SubmitAIMediaAuditJobRequest) Validate() error {
	return dara.Validate(s)
}
