// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyChatappTemplateShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCategory(v string) *ModifyChatappTemplateShrinkRequest
	GetCategory() *string
	SetCategoryChangePaused(v bool) *ModifyChatappTemplateShrinkRequest
	GetCategoryChangePaused() *bool
	SetComponentsShrink(v string) *ModifyChatappTemplateShrinkRequest
	GetComponentsShrink() *string
	SetCustSpaceId(v string) *ModifyChatappTemplateShrinkRequest
	GetCustSpaceId() *string
	SetCustWabaId(v string) *ModifyChatappTemplateShrinkRequest
	GetCustWabaId() *string
	SetExampleShrink(v string) *ModifyChatappTemplateShrinkRequest
	GetExampleShrink() *string
	SetIsvCode(v string) *ModifyChatappTemplateShrinkRequest
	GetIsvCode() *string
	SetLanguage(v string) *ModifyChatappTemplateShrinkRequest
	GetLanguage() *string
	SetMessageSendTtlSeconds(v int32) *ModifyChatappTemplateShrinkRequest
	GetMessageSendTtlSeconds() *int32
	SetProductSetId(v string) *ModifyChatappTemplateShrinkRequest
	GetProductSetId() *string
	SetTemplateCode(v string) *ModifyChatappTemplateShrinkRequest
	GetTemplateCode() *string
	SetTemplateName(v string) *ModifyChatappTemplateShrinkRequest
	GetTemplateName() *string
	SetTemplateType(v string) *ModifyChatappTemplateShrinkRequest
	GetTemplateType() *string
}

type ModifyChatappTemplateShrinkRequest struct {
	// The category of the template when you modify a Viber template. This parameter is invalid when you modify a WhatsApp template.
	//
	// example:
	//
	// MARKETING
	Category *string `json:"Category,omitempty" xml:"Category,omitempty"`
	// Specifies whether to pause sending the template when a utility template is changed to a marketing template.
	//
	// example:
	//
	// true
	CategoryChangePaused *bool `json:"CategoryChangePaused,omitempty" xml:"CategoryChangePaused,omitempty"`
	// The list of message template components.
	//
	// > When Category is set to AUTHENTICATION, Components cannot contain nodes with Type set to HEADER. If Type is set to BODY or FOOTER, the Text content is left empty and automatically generated.
	//
	// This parameter is required.
	ComponentsShrink *string `json:"Components,omitempty" xml:"Components,omitempty"`
	// The SpaceId of the ISV sub-customer or the instanceId of the direct customer.
	//
	// example:
	//
	// cams-did***
	CustSpaceId *string `json:"CustSpaceId,omitempty" xml:"CustSpaceId,omitempty"`
	// The WabaId of the ISV customer. This parameter is deprecated. Use CustSpaceId instead.
	//
	// example:
	//
	// 939***
	CustWabaId *string `json:"CustWabaId,omitempty" xml:"CustWabaId,omitempty"`
	// The variables in a key-value structure.
	//
	// example:
	//
	// {}
	ExampleShrink *string `json:"Example,omitempty" xml:"Example,omitempty"`
	// Deprecated
	//
	// The ISV verification code used to verify whether the RAM user is authorized by the ISV.
	//
	// example:
	//
	// 9393***
	IsvCode *string `json:"IsvCode,omitempty" xml:"IsvCode,omitempty"`
	// The language.
	//
	// This parameter is required.
	//
	// example:
	//
	// en
	Language *string `json:"Language,omitempty" xml:"Language,omitempty"`
	// The time-to-live (TTL) for sending template messages in WhatsApp. Valid values:
	//
	// - AUTHENTICATION: 30 to 900.
	//
	// - UTILITY: 30 to 43200.
	//
	// - MARKETING: 43200 to 2592000.
	//
	// example:
	//
	// 120
	MessageSendTtlSeconds *int32 `json:"MessageSendTtlSeconds,omitempty" xml:"MessageSendTtlSeconds,omitempty"`
	// productSetId
	//
	// example:
	//
	// 939***
	ProductSetId *string `json:"ProductSetId,omitempty" xml:"ProductSetId,omitempty"`
	// The code of the message template.
	//
	// example:
	//
	// 93938**
	TemplateCode *string `json:"TemplateCode,omitempty" xml:"TemplateCode,omitempty"`
	// The name of the template.
	//
	// example:
	//
	// test_name
	TemplateName *string `json:"TemplateName,omitempty" xml:"TemplateName,omitempty"`
	// The templatetype to be modified. Valid values:
	//
	// - WHATSAPP
	//
	// - VIBER
	//
	// Default value: WHATSAPP.
	//
	// example:
	//
	// WHATSAPP
	TemplateType *string `json:"TemplateType,omitempty" xml:"TemplateType,omitempty"`
}

func (s ModifyChatappTemplateShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s ModifyChatappTemplateShrinkRequest) GoString() string {
	return s.String()
}

func (s *ModifyChatappTemplateShrinkRequest) GetCategory() *string {
	return s.Category
}

func (s *ModifyChatappTemplateShrinkRequest) GetCategoryChangePaused() *bool {
	return s.CategoryChangePaused
}

func (s *ModifyChatappTemplateShrinkRequest) GetComponentsShrink() *string {
	return s.ComponentsShrink
}

func (s *ModifyChatappTemplateShrinkRequest) GetCustSpaceId() *string {
	return s.CustSpaceId
}

func (s *ModifyChatappTemplateShrinkRequest) GetCustWabaId() *string {
	return s.CustWabaId
}

func (s *ModifyChatappTemplateShrinkRequest) GetExampleShrink() *string {
	return s.ExampleShrink
}

func (s *ModifyChatappTemplateShrinkRequest) GetIsvCode() *string {
	return s.IsvCode
}

func (s *ModifyChatappTemplateShrinkRequest) GetLanguage() *string {
	return s.Language
}

func (s *ModifyChatappTemplateShrinkRequest) GetMessageSendTtlSeconds() *int32 {
	return s.MessageSendTtlSeconds
}

func (s *ModifyChatappTemplateShrinkRequest) GetProductSetId() *string {
	return s.ProductSetId
}

func (s *ModifyChatappTemplateShrinkRequest) GetTemplateCode() *string {
	return s.TemplateCode
}

func (s *ModifyChatappTemplateShrinkRequest) GetTemplateName() *string {
	return s.TemplateName
}

func (s *ModifyChatappTemplateShrinkRequest) GetTemplateType() *string {
	return s.TemplateType
}

func (s *ModifyChatappTemplateShrinkRequest) SetCategory(v string) *ModifyChatappTemplateShrinkRequest {
	s.Category = &v
	return s
}

func (s *ModifyChatappTemplateShrinkRequest) SetCategoryChangePaused(v bool) *ModifyChatappTemplateShrinkRequest {
	s.CategoryChangePaused = &v
	return s
}

func (s *ModifyChatappTemplateShrinkRequest) SetComponentsShrink(v string) *ModifyChatappTemplateShrinkRequest {
	s.ComponentsShrink = &v
	return s
}

func (s *ModifyChatappTemplateShrinkRequest) SetCustSpaceId(v string) *ModifyChatappTemplateShrinkRequest {
	s.CustSpaceId = &v
	return s
}

func (s *ModifyChatappTemplateShrinkRequest) SetCustWabaId(v string) *ModifyChatappTemplateShrinkRequest {
	s.CustWabaId = &v
	return s
}

func (s *ModifyChatappTemplateShrinkRequest) SetExampleShrink(v string) *ModifyChatappTemplateShrinkRequest {
	s.ExampleShrink = &v
	return s
}

func (s *ModifyChatappTemplateShrinkRequest) SetIsvCode(v string) *ModifyChatappTemplateShrinkRequest {
	s.IsvCode = &v
	return s
}

func (s *ModifyChatappTemplateShrinkRequest) SetLanguage(v string) *ModifyChatappTemplateShrinkRequest {
	s.Language = &v
	return s
}

func (s *ModifyChatappTemplateShrinkRequest) SetMessageSendTtlSeconds(v int32) *ModifyChatappTemplateShrinkRequest {
	s.MessageSendTtlSeconds = &v
	return s
}

func (s *ModifyChatappTemplateShrinkRequest) SetProductSetId(v string) *ModifyChatappTemplateShrinkRequest {
	s.ProductSetId = &v
	return s
}

func (s *ModifyChatappTemplateShrinkRequest) SetTemplateCode(v string) *ModifyChatappTemplateShrinkRequest {
	s.TemplateCode = &v
	return s
}

func (s *ModifyChatappTemplateShrinkRequest) SetTemplateName(v string) *ModifyChatappTemplateShrinkRequest {
	s.TemplateName = &v
	return s
}

func (s *ModifyChatappTemplateShrinkRequest) SetTemplateType(v string) *ModifyChatappTemplateShrinkRequest {
	s.TemplateType = &v
	return s
}

func (s *ModifyChatappTemplateShrinkRequest) Validate() error {
	return dara.Validate(s)
}
