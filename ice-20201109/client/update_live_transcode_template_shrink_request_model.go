// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateLiveTranscodeTemplateShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetName(v string) *UpdateLiveTranscodeTemplateShrinkRequest
	GetName() *string
	SetTemplateConfigShrink(v string) *UpdateLiveTranscodeTemplateShrinkRequest
	GetTemplateConfigShrink() *string
	SetTemplateId(v string) *UpdateLiveTranscodeTemplateShrinkRequest
	GetTemplateId() *string
}

type UpdateLiveTranscodeTemplateShrinkRequest struct {
	// The template name.
	//
	// example:
	//
	// The template 1130-2
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The template configuration.
	TemplateConfigShrink *string `json:"TemplateConfig,omitempty" xml:"TemplateConfig,omitempty"`
	// The template ID. You can obtain the ID from the [Intelligent Media Services console](https://ims.console.aliyun.com/summary) by choosing Templates > Real-time Transcoding Templates, or from the response parameters of the [Create a real-time transcoding template](https://help.aliyun.com/document_detail/449217.html) API operation.
	//
	// This parameter is required.
	//
	// example:
	//
	// ****96e8864746a0b6f3****
	TemplateId *string `json:"TemplateId,omitempty" xml:"TemplateId,omitempty"`
}

func (s UpdateLiveTranscodeTemplateShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateLiveTranscodeTemplateShrinkRequest) GoString() string {
	return s.String()
}

func (s *UpdateLiveTranscodeTemplateShrinkRequest) GetName() *string {
	return s.Name
}

func (s *UpdateLiveTranscodeTemplateShrinkRequest) GetTemplateConfigShrink() *string {
	return s.TemplateConfigShrink
}

func (s *UpdateLiveTranscodeTemplateShrinkRequest) GetTemplateId() *string {
	return s.TemplateId
}

func (s *UpdateLiveTranscodeTemplateShrinkRequest) SetName(v string) *UpdateLiveTranscodeTemplateShrinkRequest {
	s.Name = &v
	return s
}

func (s *UpdateLiveTranscodeTemplateShrinkRequest) SetTemplateConfigShrink(v string) *UpdateLiveTranscodeTemplateShrinkRequest {
	s.TemplateConfigShrink = &v
	return s
}

func (s *UpdateLiveTranscodeTemplateShrinkRequest) SetTemplateId(v string) *UpdateLiveTranscodeTemplateShrinkRequest {
	s.TemplateId = &v
	return s
}

func (s *UpdateLiveTranscodeTemplateShrinkRequest) Validate() error {
	return dara.Validate(s)
}
