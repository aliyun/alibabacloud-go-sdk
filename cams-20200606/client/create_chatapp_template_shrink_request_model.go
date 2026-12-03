// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateChatappTemplateShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAllowCategoryChange(v bool) *CreateChatappTemplateShrinkRequest
	GetAllowCategoryChange() *bool
	SetCategory(v string) *CreateChatappTemplateShrinkRequest
	GetCategory() *string
	SetCategoryChangePaused(v bool) *CreateChatappTemplateShrinkRequest
	GetCategoryChangePaused() *bool
	SetComponentsShrink(v string) *CreateChatappTemplateShrinkRequest
	GetComponentsShrink() *string
	SetCustSpaceId(v string) *CreateChatappTemplateShrinkRequest
	GetCustSpaceId() *string
	SetCustWabaId(v string) *CreateChatappTemplateShrinkRequest
	GetCustWabaId() *string
	SetExampleShrink(v string) *CreateChatappTemplateShrinkRequest
	GetExampleShrink() *string
	SetIsvCode(v string) *CreateChatappTemplateShrinkRequest
	GetIsvCode() *string
	SetLanguage(v string) *CreateChatappTemplateShrinkRequest
	GetLanguage() *string
	SetMessageSendTtlSeconds(v int32) *CreateChatappTemplateShrinkRequest
	GetMessageSendTtlSeconds() *int32
	SetName(v string) *CreateChatappTemplateShrinkRequest
	GetName() *string
	SetProductSetId(v string) *CreateChatappTemplateShrinkRequest
	GetProductSetId() *string
	SetTemplateType(v string) *CreateChatappTemplateShrinkRequest
	GetTemplateType() *string
}

type CreateChatappTemplateShrinkRequest struct {
	// Specifies whether to allow Facebook to automatically change the category of the template to improve the approval rate. This parameter is valid only when TemplateType is set to WHATSAPP.
	//
	// example:
	//
	// false
	AllowCategoryChange *bool `json:"AllowCategoryChange,omitempty" xml:"AllowCategoryChange,omitempty"`
	// The template category.
	//
	// <details>
	//
	// <summary>Valid values for WHATSAPP</summary>
	//
	//
	//
	// - AUTHENTICATION
	//
	// > The body must contain a verificationCode variable.
	//
	// - UTILITY
	//
	// - MARKETING
	//
	// </details>
	//
	// <details>
	//
	// <summary>Valid values for VIBER</summary>
	//
	//
	//
	// - AUTHENTICATION
	//
	// > The body must contain a pin variable.
	//
	// - UTILITY
	//
	// - MARKETING
	//
	// </details>
	//
	// This parameter is required.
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
	// The template content.
	//
	// This parameter is required.
	ComponentsShrink *string `json:"Components,omitempty" xml:"Components,omitempty"`
	// The SpaceId of the ISV sub-customer or the instance ID of the direct customer.
	//
	// example:
	//
	// cams-jd***
	CustSpaceId *string `json:"CustSpaceId,omitempty" xml:"CustSpaceId,omitempty"`
	// Deprecated
	//
	// The WabaId of the ISV customer. This parameter will be deprecated. Use CustSpaceId instead.
	//
	// example:
	//
	// 9393***
	CustWabaId *string `json:"CustWabaId,omitempty" xml:"CustWabaId,omitempty"`
	// The variables in key-value format.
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
	// idk***
	IsvCode *string `json:"IsvCode,omitempty" xml:"IsvCode,omitempty"`
	// The language.
	//
	// This parameter is required.
	//
	// example:
	//
	// en
	Language *string `json:"Language,omitempty" xml:"Language,omitempty"`
	// The validity period of the template message sent in WhatsApp.
	//
	// > Valid values:
	//
	// > - AUTHENTICATION: 30 to 900
	//
	// > - UTILITY: 30 to 43200
	//
	// > - MARKETING: 43200 to 2592000
	//
	// example:
	//
	// 62
	MessageSendTtlSeconds *int32 `json:"MessageSendTtlSeconds,omitempty" xml:"MessageSendTtlSeconds,omitempty"`
	// The template name.
	//
	// This parameter is required.
	//
	// example:
	//
	// test
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// productSetId
	//
	// example:
	//
	// 9928**
	ProductSetId *string `json:"ProductSetId,omitempty" xml:"ProductSetId,omitempty"`
	// The templatetype.
	//
	// This parameter is required.
	//
	// example:
	//
	// WHATSAPP
	TemplateType *string `json:"TemplateType,omitempty" xml:"TemplateType,omitempty"`
}

func (s CreateChatappTemplateShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateChatappTemplateShrinkRequest) GoString() string {
	return s.String()
}

func (s *CreateChatappTemplateShrinkRequest) GetAllowCategoryChange() *bool {
	return s.AllowCategoryChange
}

func (s *CreateChatappTemplateShrinkRequest) GetCategory() *string {
	return s.Category
}

func (s *CreateChatappTemplateShrinkRequest) GetCategoryChangePaused() *bool {
	return s.CategoryChangePaused
}

func (s *CreateChatappTemplateShrinkRequest) GetComponentsShrink() *string {
	return s.ComponentsShrink
}

func (s *CreateChatappTemplateShrinkRequest) GetCustSpaceId() *string {
	return s.CustSpaceId
}

func (s *CreateChatappTemplateShrinkRequest) GetCustWabaId() *string {
	return s.CustWabaId
}

func (s *CreateChatappTemplateShrinkRequest) GetExampleShrink() *string {
	return s.ExampleShrink
}

func (s *CreateChatappTemplateShrinkRequest) GetIsvCode() *string {
	return s.IsvCode
}

func (s *CreateChatappTemplateShrinkRequest) GetLanguage() *string {
	return s.Language
}

func (s *CreateChatappTemplateShrinkRequest) GetMessageSendTtlSeconds() *int32 {
	return s.MessageSendTtlSeconds
}

func (s *CreateChatappTemplateShrinkRequest) GetName() *string {
	return s.Name
}

func (s *CreateChatappTemplateShrinkRequest) GetProductSetId() *string {
	return s.ProductSetId
}

func (s *CreateChatappTemplateShrinkRequest) GetTemplateType() *string {
	return s.TemplateType
}

func (s *CreateChatappTemplateShrinkRequest) SetAllowCategoryChange(v bool) *CreateChatappTemplateShrinkRequest {
	s.AllowCategoryChange = &v
	return s
}

func (s *CreateChatappTemplateShrinkRequest) SetCategory(v string) *CreateChatappTemplateShrinkRequest {
	s.Category = &v
	return s
}

func (s *CreateChatappTemplateShrinkRequest) SetCategoryChangePaused(v bool) *CreateChatappTemplateShrinkRequest {
	s.CategoryChangePaused = &v
	return s
}

func (s *CreateChatappTemplateShrinkRequest) SetComponentsShrink(v string) *CreateChatappTemplateShrinkRequest {
	s.ComponentsShrink = &v
	return s
}

func (s *CreateChatappTemplateShrinkRequest) SetCustSpaceId(v string) *CreateChatappTemplateShrinkRequest {
	s.CustSpaceId = &v
	return s
}

func (s *CreateChatappTemplateShrinkRequest) SetCustWabaId(v string) *CreateChatappTemplateShrinkRequest {
	s.CustWabaId = &v
	return s
}

func (s *CreateChatappTemplateShrinkRequest) SetExampleShrink(v string) *CreateChatappTemplateShrinkRequest {
	s.ExampleShrink = &v
	return s
}

func (s *CreateChatappTemplateShrinkRequest) SetIsvCode(v string) *CreateChatappTemplateShrinkRequest {
	s.IsvCode = &v
	return s
}

func (s *CreateChatappTemplateShrinkRequest) SetLanguage(v string) *CreateChatappTemplateShrinkRequest {
	s.Language = &v
	return s
}

func (s *CreateChatappTemplateShrinkRequest) SetMessageSendTtlSeconds(v int32) *CreateChatappTemplateShrinkRequest {
	s.MessageSendTtlSeconds = &v
	return s
}

func (s *CreateChatappTemplateShrinkRequest) SetName(v string) *CreateChatappTemplateShrinkRequest {
	s.Name = &v
	return s
}

func (s *CreateChatappTemplateShrinkRequest) SetProductSetId(v string) *CreateChatappTemplateShrinkRequest {
	s.ProductSetId = &v
	return s
}

func (s *CreateChatappTemplateShrinkRequest) SetTemplateType(v string) *CreateChatappTemplateShrinkRequest {
	s.TemplateType = &v
	return s
}

func (s *CreateChatappTemplateShrinkRequest) Validate() error {
	return dara.Validate(s)
}
