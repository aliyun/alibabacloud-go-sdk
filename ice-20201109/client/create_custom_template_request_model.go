// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateCustomTemplateRequest interface {
	dara.Model
	String() string
	GoString() string
	SetName(v string) *CreateCustomTemplateRequest
	GetName() *string
	SetSubtype(v int32) *CreateCustomTemplateRequest
	GetSubtype() *int32
	SetTemplateConfig(v string) *CreateCustomTemplateRequest
	GetTemplateConfig() *string
	SetType(v int32) *CreateCustomTemplateRequest
	GetType() *int32
}

type CreateCustomTemplateRequest struct {
	// The name of the template.
	//
	// This parameter is required.
	//
	// example:
	//
	// test-template
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The subtype of the template.
	//
	// Subtypes of transcoding templates:
	//
	// - 1: normal transcoding template (Normal)
	//
	// - 2: audio transcoding template (AudioTranscode)
	//
	// - 3: remuxing (Remux)
	//
	// - 4: Narrow Band HD 1.0 (NarrowBandV1)
	//
	// - 5: Narrow Band HD 2.0 (NarrowBandV2)
	//
	// Subtypes of snapshot templates:
	//
	// - 1: normal snapshot or static snapshot (Normal)
	//
	// - 2: sprite snapshot (Sprite)
	//
	// - 3: WebVTT snapshot (WebVtt)
	//
	// Subtypes of AI-based content moderation templates:
	//
	// - 1: video moderation (Video)
	//
	// - 2: audio moderation (Audio)
	//
	// - 3: image moderation (Image)
	//
	// Subtypes of AI-based smart erasure templates:
	//
	// - 1: icon erasure (VideoDelogo)
	//
	// - 2: subtitle erasure (VideoDetext)
	//
	// example:
	//
	// 1
	Subtype *int32 `json:"Subtype,omitempty" xml:"Subtype,omitempty"`
	// The template configuration. For detailed metric description, see [Template parameters](https://help.aliyun.com/document_detail/448291.html).
	//
	// This parameter is required.
	//
	// example:
	//
	// {"Container":{"Format":"flv"},"Video":{},"Audio":{}}
	TemplateConfig *string `json:"TemplateConfig,omitempty" xml:"TemplateConfig,omitempty"`
	// The templatetype. Valid values:
	//
	// - 1: transcoding template
	//
	// - 2: snapshot template
	//
	// - 3: animated image template
	//
	// - 4: image watermark template
	//
	// - 5: text watermark template
	//
	// - 6: subtitle template
	//
	// - 7: AI-based content moderation
	//
	// - 8: AI-based smart thumbnail
	//
	// - 9: AI-based smart erasure
	//
	// - 10: AI-based DNA template
	//
	// - 11: AI-based label template
	//
	// This parameter is required.
	//
	// example:
	//
	// 1
	Type *int32 `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s CreateCustomTemplateRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateCustomTemplateRequest) GoString() string {
	return s.String()
}

func (s *CreateCustomTemplateRequest) GetName() *string {
	return s.Name
}

func (s *CreateCustomTemplateRequest) GetSubtype() *int32 {
	return s.Subtype
}

func (s *CreateCustomTemplateRequest) GetTemplateConfig() *string {
	return s.TemplateConfig
}

func (s *CreateCustomTemplateRequest) GetType() *int32 {
	return s.Type
}

func (s *CreateCustomTemplateRequest) SetName(v string) *CreateCustomTemplateRequest {
	s.Name = &v
	return s
}

func (s *CreateCustomTemplateRequest) SetSubtype(v int32) *CreateCustomTemplateRequest {
	s.Subtype = &v
	return s
}

func (s *CreateCustomTemplateRequest) SetTemplateConfig(v string) *CreateCustomTemplateRequest {
	s.TemplateConfig = &v
	return s
}

func (s *CreateCustomTemplateRequest) SetType(v int32) *CreateCustomTemplateRequest {
	s.Type = &v
	return s
}

func (s *CreateCustomTemplateRequest) Validate() error {
	return dara.Validate(s)
}
