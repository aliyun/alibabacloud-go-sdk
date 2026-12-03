// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateChatappTemplateRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAllowCategoryChange(v bool) *CreateChatappTemplateRequest
	GetAllowCategoryChange() *bool
	SetCategory(v string) *CreateChatappTemplateRequest
	GetCategory() *string
	SetCategoryChangePaused(v bool) *CreateChatappTemplateRequest
	GetCategoryChangePaused() *bool
	SetComponents(v []*CreateChatappTemplateRequestComponents) *CreateChatappTemplateRequest
	GetComponents() []*CreateChatappTemplateRequestComponents
	SetCustSpaceId(v string) *CreateChatappTemplateRequest
	GetCustSpaceId() *string
	SetCustWabaId(v string) *CreateChatappTemplateRequest
	GetCustWabaId() *string
	SetExample(v map[string]*string) *CreateChatappTemplateRequest
	GetExample() map[string]*string
	SetIsvCode(v string) *CreateChatappTemplateRequest
	GetIsvCode() *string
	SetLanguage(v string) *CreateChatappTemplateRequest
	GetLanguage() *string
	SetMessageSendTtlSeconds(v int32) *CreateChatappTemplateRequest
	GetMessageSendTtlSeconds() *int32
	SetName(v string) *CreateChatappTemplateRequest
	GetName() *string
	SetProductSetId(v string) *CreateChatappTemplateRequest
	GetProductSetId() *string
	SetTemplateType(v string) *CreateChatappTemplateRequest
	GetTemplateType() *string
}

type CreateChatappTemplateRequest struct {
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
	Components []*CreateChatappTemplateRequestComponents `json:"Components,omitempty" xml:"Components,omitempty" type:"Repeated"`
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
	Example map[string]*string `json:"Example,omitempty" xml:"Example,omitempty"`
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

func (s CreateChatappTemplateRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateChatappTemplateRequest) GoString() string {
	return s.String()
}

func (s *CreateChatappTemplateRequest) GetAllowCategoryChange() *bool {
	return s.AllowCategoryChange
}

func (s *CreateChatappTemplateRequest) GetCategory() *string {
	return s.Category
}

func (s *CreateChatappTemplateRequest) GetCategoryChangePaused() *bool {
	return s.CategoryChangePaused
}

func (s *CreateChatappTemplateRequest) GetComponents() []*CreateChatappTemplateRequestComponents {
	return s.Components
}

func (s *CreateChatappTemplateRequest) GetCustSpaceId() *string {
	return s.CustSpaceId
}

func (s *CreateChatappTemplateRequest) GetCustWabaId() *string {
	return s.CustWabaId
}

func (s *CreateChatappTemplateRequest) GetExample() map[string]*string {
	return s.Example
}

func (s *CreateChatappTemplateRequest) GetIsvCode() *string {
	return s.IsvCode
}

func (s *CreateChatappTemplateRequest) GetLanguage() *string {
	return s.Language
}

func (s *CreateChatappTemplateRequest) GetMessageSendTtlSeconds() *int32 {
	return s.MessageSendTtlSeconds
}

func (s *CreateChatappTemplateRequest) GetName() *string {
	return s.Name
}

func (s *CreateChatappTemplateRequest) GetProductSetId() *string {
	return s.ProductSetId
}

func (s *CreateChatappTemplateRequest) GetTemplateType() *string {
	return s.TemplateType
}

func (s *CreateChatappTemplateRequest) SetAllowCategoryChange(v bool) *CreateChatappTemplateRequest {
	s.AllowCategoryChange = &v
	return s
}

func (s *CreateChatappTemplateRequest) SetCategory(v string) *CreateChatappTemplateRequest {
	s.Category = &v
	return s
}

func (s *CreateChatappTemplateRequest) SetCategoryChangePaused(v bool) *CreateChatappTemplateRequest {
	s.CategoryChangePaused = &v
	return s
}

func (s *CreateChatappTemplateRequest) SetComponents(v []*CreateChatappTemplateRequestComponents) *CreateChatappTemplateRequest {
	s.Components = v
	return s
}

func (s *CreateChatappTemplateRequest) SetCustSpaceId(v string) *CreateChatappTemplateRequest {
	s.CustSpaceId = &v
	return s
}

func (s *CreateChatappTemplateRequest) SetCustWabaId(v string) *CreateChatappTemplateRequest {
	s.CustWabaId = &v
	return s
}

func (s *CreateChatappTemplateRequest) SetExample(v map[string]*string) *CreateChatappTemplateRequest {
	s.Example = v
	return s
}

func (s *CreateChatappTemplateRequest) SetIsvCode(v string) *CreateChatappTemplateRequest {
	s.IsvCode = &v
	return s
}

func (s *CreateChatappTemplateRequest) SetLanguage(v string) *CreateChatappTemplateRequest {
	s.Language = &v
	return s
}

func (s *CreateChatappTemplateRequest) SetMessageSendTtlSeconds(v int32) *CreateChatappTemplateRequest {
	s.MessageSendTtlSeconds = &v
	return s
}

func (s *CreateChatappTemplateRequest) SetName(v string) *CreateChatappTemplateRequest {
	s.Name = &v
	return s
}

func (s *CreateChatappTemplateRequest) SetProductSetId(v string) *CreateChatappTemplateRequest {
	s.ProductSetId = &v
	return s
}

func (s *CreateChatappTemplateRequest) SetTemplateType(v string) *CreateChatappTemplateRequest {
	s.TemplateType = &v
	return s
}

func (s *CreateChatappTemplateRequest) Validate() error {
	if s.Components != nil {
		for _, item := range s.Components {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type CreateChatappTemplateRequestComponents struct {
	// Specifies whether to display a warning message above the body advising users not to share their verification code with others. This parameter is valid only for WhatsApp templates where the category is Authentication and the component type is Body.
	//
	// example:
	//
	// false
	AddSecretRecommendation *bool `json:"AddSecretRecommendation,omitempty" xml:"AddSecretRecommendation,omitempty"`
	// The buttons.
	Buttons []*CreateChatappTemplateRequestComponentsButtons `json:"Buttons,omitempty" xml:"Buttons,omitempty" type:"Repeated"`
	// The caption. You can add a caption when the type is Header and the format is IMAGE, DOCUMENT, or VIDEO.
	//
	// example:
	//
	// This is a video
	Caption *string `json:"Caption,omitempty" xml:"Caption,omitempty"`
	// The list of cards in the carousel template.
	//
	// example:
	//
	// []
	Cards []*CreateChatappTemplateRequestComponentsCards `json:"Cards,omitempty" xml:"Cards,omitempty" type:"Repeated"`
	// The validity period of the verification code in minutes for WhatsApp authentication templates. This parameter is valid only for WhatsApp messages where the category is Authentication and the component type is Footer. This information is displayed in the footer.
	//
	// example:
	//
	// 5
	CodeExpirationMinutes *int32 `json:"CodeExpirationMinutes,omitempty" xml:"CodeExpirationMinutes,omitempty"`
	// The duration of the Viber video message. Valid values: 0 to 600.
	//
	// example:
	//
	// 120
	Duration *int32 `json:"Duration,omitempty" xml:"Duration,omitempty"`
	// The file name. You can specify a file name when the type is Header and the format is DOCUMENT.
	//
	// example:
	//
	// name.txt
	FileName *string `json:"FileName,omitempty" xml:"FileName,omitempty"`
	// The file type of the Viber file message.
	//
	// example:
	//
	// docx
	FileType *string `json:"FileType,omitempty" xml:"FileType,omitempty"`
	// The format. Valid values: TEXT, IMAGE, DOCUMENT, and VIDEO.
	//
	// example:
	//
	// IMAGE
	Format *string `json:"Format,omitempty" xml:"Format,omitempty"`
	// Specifies whether the limited-time offer (LTO) template has an expiration time.
	//
	// example:
	//
	// true
	HasExpiration *bool `json:"HasExpiration,omitempty" xml:"HasExpiration,omitempty"`
	// The text of the message to be sent.
	//
	// example:
	//
	// body
	Text *string `json:"Text,omitempty" xml:"Text,omitempty"`
	// The thumbnail for Viber video messages.
	//
	// example:
	//
	// https://img.png
	ThumbUrl *string `json:"ThumbUrl,omitempty" xml:"ThumbUrl,omitempty"`
	// The component type.
	//
	// Valid values: BODY, HEADER, FOOTER, and BUTTONS.
	//
	// This parameter is required.
	//
	// example:
	//
	// HEADER
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
	// The media path.
	//
	// example:
	//
	// https://img.png
	Url *string `json:"Url,omitempty" xml:"Url,omitempty"`
}

func (s CreateChatappTemplateRequestComponents) String() string {
	return dara.Prettify(s)
}

func (s CreateChatappTemplateRequestComponents) GoString() string {
	return s.String()
}

func (s *CreateChatappTemplateRequestComponents) GetAddSecretRecommendation() *bool {
	return s.AddSecretRecommendation
}

func (s *CreateChatappTemplateRequestComponents) GetButtons() []*CreateChatappTemplateRequestComponentsButtons {
	return s.Buttons
}

func (s *CreateChatappTemplateRequestComponents) GetCaption() *string {
	return s.Caption
}

func (s *CreateChatappTemplateRequestComponents) GetCards() []*CreateChatappTemplateRequestComponentsCards {
	return s.Cards
}

func (s *CreateChatappTemplateRequestComponents) GetCodeExpirationMinutes() *int32 {
	return s.CodeExpirationMinutes
}

func (s *CreateChatappTemplateRequestComponents) GetDuration() *int32 {
	return s.Duration
}

func (s *CreateChatappTemplateRequestComponents) GetFileName() *string {
	return s.FileName
}

func (s *CreateChatappTemplateRequestComponents) GetFileType() *string {
	return s.FileType
}

func (s *CreateChatappTemplateRequestComponents) GetFormat() *string {
	return s.Format
}

func (s *CreateChatappTemplateRequestComponents) GetHasExpiration() *bool {
	return s.HasExpiration
}

func (s *CreateChatappTemplateRequestComponents) GetText() *string {
	return s.Text
}

func (s *CreateChatappTemplateRequestComponents) GetThumbUrl() *string {
	return s.ThumbUrl
}

func (s *CreateChatappTemplateRequestComponents) GetType() *string {
	return s.Type
}

func (s *CreateChatappTemplateRequestComponents) GetUrl() *string {
	return s.Url
}

func (s *CreateChatappTemplateRequestComponents) SetAddSecretRecommendation(v bool) *CreateChatappTemplateRequestComponents {
	s.AddSecretRecommendation = &v
	return s
}

func (s *CreateChatappTemplateRequestComponents) SetButtons(v []*CreateChatappTemplateRequestComponentsButtons) *CreateChatappTemplateRequestComponents {
	s.Buttons = v
	return s
}

func (s *CreateChatappTemplateRequestComponents) SetCaption(v string) *CreateChatappTemplateRequestComponents {
	s.Caption = &v
	return s
}

func (s *CreateChatappTemplateRequestComponents) SetCards(v []*CreateChatappTemplateRequestComponentsCards) *CreateChatappTemplateRequestComponents {
	s.Cards = v
	return s
}

func (s *CreateChatappTemplateRequestComponents) SetCodeExpirationMinutes(v int32) *CreateChatappTemplateRequestComponents {
	s.CodeExpirationMinutes = &v
	return s
}

func (s *CreateChatappTemplateRequestComponents) SetDuration(v int32) *CreateChatappTemplateRequestComponents {
	s.Duration = &v
	return s
}

func (s *CreateChatappTemplateRequestComponents) SetFileName(v string) *CreateChatappTemplateRequestComponents {
	s.FileName = &v
	return s
}

func (s *CreateChatappTemplateRequestComponents) SetFileType(v string) *CreateChatappTemplateRequestComponents {
	s.FileType = &v
	return s
}

func (s *CreateChatappTemplateRequestComponents) SetFormat(v string) *CreateChatappTemplateRequestComponents {
	s.Format = &v
	return s
}

func (s *CreateChatappTemplateRequestComponents) SetHasExpiration(v bool) *CreateChatappTemplateRequestComponents {
	s.HasExpiration = &v
	return s
}

func (s *CreateChatappTemplateRequestComponents) SetText(v string) *CreateChatappTemplateRequestComponents {
	s.Text = &v
	return s
}

func (s *CreateChatappTemplateRequestComponents) SetThumbUrl(v string) *CreateChatappTemplateRequestComponents {
	s.ThumbUrl = &v
	return s
}

func (s *CreateChatappTemplateRequestComponents) SetType(v string) *CreateChatappTemplateRequestComponents {
	s.Type = &v
	return s
}

func (s *CreateChatappTemplateRequestComponents) SetUrl(v string) *CreateChatappTemplateRequestComponents {
	s.Url = &v
	return s
}

func (s *CreateChatappTemplateRequestComponents) Validate() error {
	if s.Buttons != nil {
		for _, item := range s.Buttons {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.Cards != nil {
		for _, item := range s.Cards {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type CreateChatappTemplateRequestComponentsButtons struct {
	// The button text for the WhatsApp autofill operation. This parameter is required for WhatsApp templates where the category is Authentication and the button type is ONE_TAP.
	//
	// example:
	//
	// Autofill
	AutofillText *string `json:"AutofillText,omitempty" xml:"AutofillText,omitempty"`
	// The coupon code.
	//
	// example:
	//
	// 23838jdjdj
	CouponCode *string `json:"CouponCode,omitempty" xml:"CouponCode,omitempty"`
	// The flow data event type. Valid values: NAVIGATE and DATA_EXCHANGE.
	//
	// example:
	//
	// NAVIGATE
	FlowAction *string `json:"FlowAction,omitempty" xml:"FlowAction,omitempty"`
	// Flow id
	//
	// example:
	//
	// 28383872***
	FlowId *string `json:"FlowId,omitempty" xml:"FlowId,omitempty"`
	// Specifies whether the button is a marketing opt-out button. If a customer clicks this button and send control operations are configured on the Chat App Message Service platform, subsequent marketing messages are not sent to the customer. This parameter is valid only for WhatsApp templates where the category is Marketing and the button type is QUICK_REPLY.
	//
	// example:
	//
	// true
	IsOptOut *bool `json:"IsOptOut,omitempty" xml:"IsOptOut,omitempty"`
	// The navigation screen. This parameter is required when FlowAction is set to NAVIGATE.
	//
	// example:
	//
	// SIGN_UP
	NavigateScreen *string `json:"NavigateScreen,omitempty" xml:"NavigateScreen,omitempty"`
	// The package name of the application invoked by WhatsApp. This parameter is valid for WhatsApp templates where the category is Authentication and the button type is ONE_TAP or ZERO_TAP.
	//
	// example:
	//
	// com.aliyun.pack.***
	PackageName *string `json:"PackageName,omitempty" xml:"PackageName,omitempty"`
	// The phone number.
	//
	// example:
	//
	// 8613800**
	PhoneNumber *string `json:"PhoneNumber,omitempty" xml:"PhoneNumber,omitempty"`
	// The signature hash value of the application invoked by WhatsApp. This parameter is valid for WhatsApp templates where the category is Authentication and the button type is ONE_TAP or ZERO_TAP.
	//
	// example:
	//
	// 293882
	SignatureHash *string `json:"SignatureHash,omitempty" xml:"SignatureHash,omitempty"`
	// The applications supported by the ONE_TAP or ZERO_TAP verification code.
	SupportedApps []*CreateChatappTemplateRequestComponentsButtonsSupportedApps `json:"SupportedApps,omitempty" xml:"SupportedApps,omitempty" type:"Repeated"`
	// The text of the message to be sent.
	//
	// example:
	//
	// CTA
	Text *string `json:"Text,omitempty" xml:"Text,omitempty"`
	// The validity period.
	//
	// example:
	//
	// 10800
	TtlMinutes *int64 `json:"TtlMinutes,omitempty" xml:"TtlMinutes,omitempty"`
	// The button type. Valid values: PHONE_NUMBER, URL, and QUICK_REPLY.
	//
	// This parameter is required.
	//
	// example:
	//
	// URL
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
	// The URL to be accessed when the button is clicked.
	//
	// example:
	//
	// https://aliyun.com
	Url *string `json:"Url,omitempty" xml:"Url,omitempty"`
	// The URL type. Valid values: static and dynamic.
	//
	// example:
	//
	// static
	UrlType *string `json:"UrlType,omitempty" xml:"UrlType,omitempty"`
}

func (s CreateChatappTemplateRequestComponentsButtons) String() string {
	return dara.Prettify(s)
}

func (s CreateChatappTemplateRequestComponentsButtons) GoString() string {
	return s.String()
}

func (s *CreateChatappTemplateRequestComponentsButtons) GetAutofillText() *string {
	return s.AutofillText
}

func (s *CreateChatappTemplateRequestComponentsButtons) GetCouponCode() *string {
	return s.CouponCode
}

func (s *CreateChatappTemplateRequestComponentsButtons) GetFlowAction() *string {
	return s.FlowAction
}

func (s *CreateChatappTemplateRequestComponentsButtons) GetFlowId() *string {
	return s.FlowId
}

func (s *CreateChatappTemplateRequestComponentsButtons) GetIsOptOut() *bool {
	return s.IsOptOut
}

func (s *CreateChatappTemplateRequestComponentsButtons) GetNavigateScreen() *string {
	return s.NavigateScreen
}

func (s *CreateChatappTemplateRequestComponentsButtons) GetPackageName() *string {
	return s.PackageName
}

func (s *CreateChatappTemplateRequestComponentsButtons) GetPhoneNumber() *string {
	return s.PhoneNumber
}

func (s *CreateChatappTemplateRequestComponentsButtons) GetSignatureHash() *string {
	return s.SignatureHash
}

func (s *CreateChatappTemplateRequestComponentsButtons) GetSupportedApps() []*CreateChatappTemplateRequestComponentsButtonsSupportedApps {
	return s.SupportedApps
}

func (s *CreateChatappTemplateRequestComponentsButtons) GetText() *string {
	return s.Text
}

func (s *CreateChatappTemplateRequestComponentsButtons) GetTtlMinutes() *int64 {
	return s.TtlMinutes
}

func (s *CreateChatappTemplateRequestComponentsButtons) GetType() *string {
	return s.Type
}

func (s *CreateChatappTemplateRequestComponentsButtons) GetUrl() *string {
	return s.Url
}

func (s *CreateChatappTemplateRequestComponentsButtons) GetUrlType() *string {
	return s.UrlType
}

func (s *CreateChatappTemplateRequestComponentsButtons) SetAutofillText(v string) *CreateChatappTemplateRequestComponentsButtons {
	s.AutofillText = &v
	return s
}

func (s *CreateChatappTemplateRequestComponentsButtons) SetCouponCode(v string) *CreateChatappTemplateRequestComponentsButtons {
	s.CouponCode = &v
	return s
}

func (s *CreateChatappTemplateRequestComponentsButtons) SetFlowAction(v string) *CreateChatappTemplateRequestComponentsButtons {
	s.FlowAction = &v
	return s
}

func (s *CreateChatappTemplateRequestComponentsButtons) SetFlowId(v string) *CreateChatappTemplateRequestComponentsButtons {
	s.FlowId = &v
	return s
}

func (s *CreateChatappTemplateRequestComponentsButtons) SetIsOptOut(v bool) *CreateChatappTemplateRequestComponentsButtons {
	s.IsOptOut = &v
	return s
}

func (s *CreateChatappTemplateRequestComponentsButtons) SetNavigateScreen(v string) *CreateChatappTemplateRequestComponentsButtons {
	s.NavigateScreen = &v
	return s
}

func (s *CreateChatappTemplateRequestComponentsButtons) SetPackageName(v string) *CreateChatappTemplateRequestComponentsButtons {
	s.PackageName = &v
	return s
}

func (s *CreateChatappTemplateRequestComponentsButtons) SetPhoneNumber(v string) *CreateChatappTemplateRequestComponentsButtons {
	s.PhoneNumber = &v
	return s
}

func (s *CreateChatappTemplateRequestComponentsButtons) SetSignatureHash(v string) *CreateChatappTemplateRequestComponentsButtons {
	s.SignatureHash = &v
	return s
}

func (s *CreateChatappTemplateRequestComponentsButtons) SetSupportedApps(v []*CreateChatappTemplateRequestComponentsButtonsSupportedApps) *CreateChatappTemplateRequestComponentsButtons {
	s.SupportedApps = v
	return s
}

func (s *CreateChatappTemplateRequestComponentsButtons) SetText(v string) *CreateChatappTemplateRequestComponentsButtons {
	s.Text = &v
	return s
}

func (s *CreateChatappTemplateRequestComponentsButtons) SetTtlMinutes(v int64) *CreateChatappTemplateRequestComponentsButtons {
	s.TtlMinutes = &v
	return s
}

func (s *CreateChatappTemplateRequestComponentsButtons) SetType(v string) *CreateChatappTemplateRequestComponentsButtons {
	s.Type = &v
	return s
}

func (s *CreateChatappTemplateRequestComponentsButtons) SetUrl(v string) *CreateChatappTemplateRequestComponentsButtons {
	s.Url = &v
	return s
}

func (s *CreateChatappTemplateRequestComponentsButtons) SetUrlType(v string) *CreateChatappTemplateRequestComponentsButtons {
	s.UrlType = &v
	return s
}

func (s *CreateChatappTemplateRequestComponentsButtons) Validate() error {
	if s.SupportedApps != nil {
		for _, item := range s.SupportedApps {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type CreateChatappTemplateRequestComponentsButtonsSupportedApps struct {
	// The package name of the application invoked by WhatsApp. This parameter is valid for WhatsApp templates where the category is Authentication and the button type is ONE_TAP or ZERO_TAP.
	//
	// example:
	//
	// com.aliyun.pack.***
	PackageName *string `json:"PackageName,omitempty" xml:"PackageName,omitempty"`
	// The signature hash value of the application invoked by WhatsApp. This parameter is valid for WhatsApp templates where the category is Authentication and the button type is ONE_TAP or ZERO_TAP.
	//
	// example:
	//
	// 293882
	SignatureHash *string `json:"SignatureHash,omitempty" xml:"SignatureHash,omitempty"`
}

func (s CreateChatappTemplateRequestComponentsButtonsSupportedApps) String() string {
	return dara.Prettify(s)
}

func (s CreateChatappTemplateRequestComponentsButtonsSupportedApps) GoString() string {
	return s.String()
}

func (s *CreateChatappTemplateRequestComponentsButtonsSupportedApps) GetPackageName() *string {
	return s.PackageName
}

func (s *CreateChatappTemplateRequestComponentsButtonsSupportedApps) GetSignatureHash() *string {
	return s.SignatureHash
}

func (s *CreateChatappTemplateRequestComponentsButtonsSupportedApps) SetPackageName(v string) *CreateChatappTemplateRequestComponentsButtonsSupportedApps {
	s.PackageName = &v
	return s
}

func (s *CreateChatappTemplateRequestComponentsButtonsSupportedApps) SetSignatureHash(v string) *CreateChatappTemplateRequestComponentsButtonsSupportedApps {
	s.SignatureHash = &v
	return s
}

func (s *CreateChatappTemplateRequestComponentsButtonsSupportedApps) Validate() error {
	return dara.Validate(s)
}

type CreateChatappTemplateRequestComponentsCards struct {
	// The list of components in the carousel card.
	CardComponents []*CreateChatappTemplateRequestComponentsCardsCardComponents `json:"CardComponents,omitempty" xml:"CardComponents,omitempty" type:"Repeated"`
}

func (s CreateChatappTemplateRequestComponentsCards) String() string {
	return dara.Prettify(s)
}

func (s CreateChatappTemplateRequestComponentsCards) GoString() string {
	return s.String()
}

func (s *CreateChatappTemplateRequestComponentsCards) GetCardComponents() []*CreateChatappTemplateRequestComponentsCardsCardComponents {
	return s.CardComponents
}

func (s *CreateChatappTemplateRequestComponentsCards) SetCardComponents(v []*CreateChatappTemplateRequestComponentsCardsCardComponents) *CreateChatappTemplateRequestComponentsCards {
	s.CardComponents = v
	return s
}

func (s *CreateChatappTemplateRequestComponentsCards) Validate() error {
	if s.CardComponents != nil {
		for _, item := range s.CardComponents {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type CreateChatappTemplateRequestComponentsCardsCardComponents struct {
	// The buttons in the carousel card. The button type, name, and order must be consistent across all cards. Each card can have a maximum of two buttons.
	Buttons []*CreateChatappTemplateRequestComponentsCardsCardComponentsButtons `json:"Buttons,omitempty" xml:"Buttons,omitempty" type:"Repeated"`
	// The header format in the carousel template. Only IMAGE and VIDEO are supported. The header format must be consistent across all cards. Valid values: IMAGE and VIDEO.
	//
	// example:
	//
	// IMAGE
	Format *string `json:"Format,omitempty" xml:"Format,omitempty"`
	// The body text in the carousel card.
	//
	// example:
	//
	// text
	Text *string `json:"Text,omitempty" xml:"Text,omitempty"`
	// The component type. Valid values: BODY, HEADER, and BUTTONS.
	//
	// This parameter is required.
	//
	// example:
	//
	// BODY
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
	// The URL of the image or video in the header.
	//
	// example:
	//
	// https://aliyun.com
	Url *string `json:"Url,omitempty" xml:"Url,omitempty"`
}

func (s CreateChatappTemplateRequestComponentsCardsCardComponents) String() string {
	return dara.Prettify(s)
}

func (s CreateChatappTemplateRequestComponentsCardsCardComponents) GoString() string {
	return s.String()
}

func (s *CreateChatappTemplateRequestComponentsCardsCardComponents) GetButtons() []*CreateChatappTemplateRequestComponentsCardsCardComponentsButtons {
	return s.Buttons
}

func (s *CreateChatappTemplateRequestComponentsCardsCardComponents) GetFormat() *string {
	return s.Format
}

func (s *CreateChatappTemplateRequestComponentsCardsCardComponents) GetText() *string {
	return s.Text
}

func (s *CreateChatappTemplateRequestComponentsCardsCardComponents) GetType() *string {
	return s.Type
}

func (s *CreateChatappTemplateRequestComponentsCardsCardComponents) GetUrl() *string {
	return s.Url
}

func (s *CreateChatappTemplateRequestComponentsCardsCardComponents) SetButtons(v []*CreateChatappTemplateRequestComponentsCardsCardComponentsButtons) *CreateChatappTemplateRequestComponentsCardsCardComponents {
	s.Buttons = v
	return s
}

func (s *CreateChatappTemplateRequestComponentsCardsCardComponents) SetFormat(v string) *CreateChatappTemplateRequestComponentsCardsCardComponents {
	s.Format = &v
	return s
}

func (s *CreateChatappTemplateRequestComponentsCardsCardComponents) SetText(v string) *CreateChatappTemplateRequestComponentsCardsCardComponents {
	s.Text = &v
	return s
}

func (s *CreateChatappTemplateRequestComponentsCardsCardComponents) SetType(v string) *CreateChatappTemplateRequestComponentsCardsCardComponents {
	s.Type = &v
	return s
}

func (s *CreateChatappTemplateRequestComponentsCardsCardComponents) SetUrl(v string) *CreateChatappTemplateRequestComponentsCardsCardComponents {
	s.Url = &v
	return s
}

func (s *CreateChatappTemplateRequestComponentsCardsCardComponents) Validate() error {
	if s.Buttons != nil {
		for _, item := range s.Buttons {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type CreateChatappTemplateRequestComponentsCardsCardComponentsButtons struct {
	// The phone number.
	//
	// example:
	//
	// 8613800**
	PhoneNumber *string `json:"PhoneNumber,omitempty" xml:"PhoneNumber,omitempty"`
	// The button text.
	//
	// example:
	//
	// CTA
	Text *string `json:"Text,omitempty" xml:"Text,omitempty"`
	// The button type in the carousel template. Valid values: URL, PHONE_NUMBER, and QUICK_REPLY.
	//
	// This parameter is required.
	//
	// example:
	//
	// URL
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
	// The URL to be accessed when the button is clicked.
	//
	// example:
	//
	// https://aliyun.com
	Url *string `json:"Url,omitempty" xml:"Url,omitempty"`
	// The URL type. Valid values: static and dynamic.
	//
	// example:
	//
	// static
	UrlType *string `json:"UrlType,omitempty" xml:"UrlType,omitempty"`
}

func (s CreateChatappTemplateRequestComponentsCardsCardComponentsButtons) String() string {
	return dara.Prettify(s)
}

func (s CreateChatappTemplateRequestComponentsCardsCardComponentsButtons) GoString() string {
	return s.String()
}

func (s *CreateChatappTemplateRequestComponentsCardsCardComponentsButtons) GetPhoneNumber() *string {
	return s.PhoneNumber
}

func (s *CreateChatappTemplateRequestComponentsCardsCardComponentsButtons) GetText() *string {
	return s.Text
}

func (s *CreateChatappTemplateRequestComponentsCardsCardComponentsButtons) GetType() *string {
	return s.Type
}

func (s *CreateChatappTemplateRequestComponentsCardsCardComponentsButtons) GetUrl() *string {
	return s.Url
}

func (s *CreateChatappTemplateRequestComponentsCardsCardComponentsButtons) GetUrlType() *string {
	return s.UrlType
}

func (s *CreateChatappTemplateRequestComponentsCardsCardComponentsButtons) SetPhoneNumber(v string) *CreateChatappTemplateRequestComponentsCardsCardComponentsButtons {
	s.PhoneNumber = &v
	return s
}

func (s *CreateChatappTemplateRequestComponentsCardsCardComponentsButtons) SetText(v string) *CreateChatappTemplateRequestComponentsCardsCardComponentsButtons {
	s.Text = &v
	return s
}

func (s *CreateChatappTemplateRequestComponentsCardsCardComponentsButtons) SetType(v string) *CreateChatappTemplateRequestComponentsCardsCardComponentsButtons {
	s.Type = &v
	return s
}

func (s *CreateChatappTemplateRequestComponentsCardsCardComponentsButtons) SetUrl(v string) *CreateChatappTemplateRequestComponentsCardsCardComponentsButtons {
	s.Url = &v
	return s
}

func (s *CreateChatappTemplateRequestComponentsCardsCardComponentsButtons) SetUrlType(v string) *CreateChatappTemplateRequestComponentsCardsCardComponentsButtons {
	s.UrlType = &v
	return s
}

func (s *CreateChatappTemplateRequestComponentsCardsCardComponentsButtons) Validate() error {
	return dara.Validate(s)
}
