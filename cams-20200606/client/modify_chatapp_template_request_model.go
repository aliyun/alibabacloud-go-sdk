// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyChatappTemplateRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCategory(v string) *ModifyChatappTemplateRequest
	GetCategory() *string
	SetCategoryChangePaused(v bool) *ModifyChatappTemplateRequest
	GetCategoryChangePaused() *bool
	SetComponents(v []*ModifyChatappTemplateRequestComponents) *ModifyChatappTemplateRequest
	GetComponents() []*ModifyChatappTemplateRequestComponents
	SetCustSpaceId(v string) *ModifyChatappTemplateRequest
	GetCustSpaceId() *string
	SetCustWabaId(v string) *ModifyChatappTemplateRequest
	GetCustWabaId() *string
	SetExample(v map[string]*string) *ModifyChatappTemplateRequest
	GetExample() map[string]*string
	SetIsvCode(v string) *ModifyChatappTemplateRequest
	GetIsvCode() *string
	SetLanguage(v string) *ModifyChatappTemplateRequest
	GetLanguage() *string
	SetMessageSendTtlSeconds(v int32) *ModifyChatappTemplateRequest
	GetMessageSendTtlSeconds() *int32
	SetProductSetId(v string) *ModifyChatappTemplateRequest
	GetProductSetId() *string
	SetTemplateCode(v string) *ModifyChatappTemplateRequest
	GetTemplateCode() *string
	SetTemplateName(v string) *ModifyChatappTemplateRequest
	GetTemplateName() *string
	SetTemplateType(v string) *ModifyChatappTemplateRequest
	GetTemplateType() *string
}

type ModifyChatappTemplateRequest struct {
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
	Components []*ModifyChatappTemplateRequestComponents `json:"Components,omitempty" xml:"Components,omitempty" type:"Repeated"`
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
	Example map[string]*string `json:"Example,omitempty" xml:"Example,omitempty"`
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

func (s ModifyChatappTemplateRequest) String() string {
	return dara.Prettify(s)
}

func (s ModifyChatappTemplateRequest) GoString() string {
	return s.String()
}

func (s *ModifyChatappTemplateRequest) GetCategory() *string {
	return s.Category
}

func (s *ModifyChatappTemplateRequest) GetCategoryChangePaused() *bool {
	return s.CategoryChangePaused
}

func (s *ModifyChatappTemplateRequest) GetComponents() []*ModifyChatappTemplateRequestComponents {
	return s.Components
}

func (s *ModifyChatappTemplateRequest) GetCustSpaceId() *string {
	return s.CustSpaceId
}

func (s *ModifyChatappTemplateRequest) GetCustWabaId() *string {
	return s.CustWabaId
}

func (s *ModifyChatappTemplateRequest) GetExample() map[string]*string {
	return s.Example
}

func (s *ModifyChatappTemplateRequest) GetIsvCode() *string {
	return s.IsvCode
}

func (s *ModifyChatappTemplateRequest) GetLanguage() *string {
	return s.Language
}

func (s *ModifyChatappTemplateRequest) GetMessageSendTtlSeconds() *int32 {
	return s.MessageSendTtlSeconds
}

func (s *ModifyChatappTemplateRequest) GetProductSetId() *string {
	return s.ProductSetId
}

func (s *ModifyChatappTemplateRequest) GetTemplateCode() *string {
	return s.TemplateCode
}

func (s *ModifyChatappTemplateRequest) GetTemplateName() *string {
	return s.TemplateName
}

func (s *ModifyChatappTemplateRequest) GetTemplateType() *string {
	return s.TemplateType
}

func (s *ModifyChatappTemplateRequest) SetCategory(v string) *ModifyChatappTemplateRequest {
	s.Category = &v
	return s
}

func (s *ModifyChatappTemplateRequest) SetCategoryChangePaused(v bool) *ModifyChatappTemplateRequest {
	s.CategoryChangePaused = &v
	return s
}

func (s *ModifyChatappTemplateRequest) SetComponents(v []*ModifyChatappTemplateRequestComponents) *ModifyChatappTemplateRequest {
	s.Components = v
	return s
}

func (s *ModifyChatappTemplateRequest) SetCustSpaceId(v string) *ModifyChatappTemplateRequest {
	s.CustSpaceId = &v
	return s
}

func (s *ModifyChatappTemplateRequest) SetCustWabaId(v string) *ModifyChatappTemplateRequest {
	s.CustWabaId = &v
	return s
}

func (s *ModifyChatappTemplateRequest) SetExample(v map[string]*string) *ModifyChatappTemplateRequest {
	s.Example = v
	return s
}

func (s *ModifyChatappTemplateRequest) SetIsvCode(v string) *ModifyChatappTemplateRequest {
	s.IsvCode = &v
	return s
}

func (s *ModifyChatappTemplateRequest) SetLanguage(v string) *ModifyChatappTemplateRequest {
	s.Language = &v
	return s
}

func (s *ModifyChatappTemplateRequest) SetMessageSendTtlSeconds(v int32) *ModifyChatappTemplateRequest {
	s.MessageSendTtlSeconds = &v
	return s
}

func (s *ModifyChatappTemplateRequest) SetProductSetId(v string) *ModifyChatappTemplateRequest {
	s.ProductSetId = &v
	return s
}

func (s *ModifyChatappTemplateRequest) SetTemplateCode(v string) *ModifyChatappTemplateRequest {
	s.TemplateCode = &v
	return s
}

func (s *ModifyChatappTemplateRequest) SetTemplateName(v string) *ModifyChatappTemplateRequest {
	s.TemplateName = &v
	return s
}

func (s *ModifyChatappTemplateRequest) SetTemplateType(v string) *ModifyChatappTemplateRequest {
	s.TemplateType = &v
	return s
}

func (s *ModifyChatappTemplateRequest) Validate() error {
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

type ModifyChatappTemplateRequestComponents struct {
	// Specifies whether to display a prompt message above the body to remind users not to share the verification code with others. This parameter is valid only for WhatsApp templates where Category is set to Authentication and the component type is Body.
	//
	// example:
	//
	// false
	AddSecretRecommendation *bool `json:"AddSecretRecommendation,omitempty" xml:"AddSecretRecommendation,omitempty"`
	// The list of buttons. This parameter applies only to **BUTTONS*	- components.
	//
	// > WhatsApp button limits
	//
	// > - For WhatsApp templates of the MARKETING or UTILITY type, a maximum of 10 buttons are allowed.
	//
	// > - Only one PHONE_NUMBER button is allowed.
	//
	// > - A maximum of two URL buttons are allowed.
	//
	// > - QUICK_REPLY buttons must not be mixed with PHONE_NUMBER or URL buttons.
	Buttons []*ModifyChatappTemplateRequestComponentsButtons `json:"Buttons,omitempty" xml:"Buttons,omitempty" type:"Repeated"`
	// The caption. You can add a caption when Type is set to Header and Format is set to IMAGE, DOCUMENT, or VIDEO.
	//
	// example:
	//
	// test
	Caption *string `json:"Caption,omitempty" xml:"Caption,omitempty"`
	// The list of carousel template cards.
	Cards []*ModifyChatappTemplateRequestComponentsCards `json:"Cards,omitempty" xml:"Cards,omitempty" type:"Repeated"`
	// The validity period of the verification code in minutes for WhatsApp authentication templates. This parameter is valid only for WhatsApp messages where Category is set to Authentication and Component Type is set to Footer. This information is displayed in the footer.
	//
	// example:
	//
	// 10
	CodeExpirationMinutes *int32 `json:"CodeExpirationMinutes,omitempty" xml:"CodeExpirationMinutes,omitempty"`
	// The duration of the Viber video message. Valid values: 0 to 600.
	//
	// example:
	//
	// 120
	Duration *int32 `json:"Duration,omitempty" xml:"Duration,omitempty"`
	// The file name. You can specify a file name when Type is set to Header and Format is set to DOCUMENT.
	//
	// example:
	//
	// txt.txt
	FileName *string `json:"FileName,omitempty" xml:"FileName,omitempty"`
	// The file type of the Viber file message.
	//
	// example:
	//
	// txt
	FileType *string `json:"FileType,omitempty" xml:"FileType,omitempty"`
	// The format. Valid values:
	//
	// - TEXT: Text.
	//
	// - IMGAGE: Image.
	//
	// - DOCUMENT: Document.
	//
	// - VIDEO: Video.
	//
	// example:
	//
	// body
	Format *string `json:"Format,omitempty" xml:"Format,omitempty"`
	// Specifies whether the LTO template has an expiration time.
	//
	// example:
	//
	// true
	HasExpiration *bool `json:"HasExpiration,omitempty" xml:"HasExpiration,omitempty"`
	// The text of the message to be sent.
	//
	// example:
	//
	// IMAGE
	Text *string `json:"Text,omitempty" xml:"Text,omitempty"`
	// The thumbnail URL for a Viber video message.
	//
	// example:
	//
	// https://img.png
	ThumbUrl *string `json:"ThumbUrl,omitempty" xml:"ThumbUrl,omitempty"`
	// The component type. Valid values: BODY, HEADER, FOOTER, and BUTTONS.
	//
	// This parameter is required.
	//
	// example:
	//
	// HEADER
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
	// The media URL.
	//
	// example:
	//
	// https://img.png
	Url *string `json:"Url,omitempty" xml:"Url,omitempty"`
}

func (s ModifyChatappTemplateRequestComponents) String() string {
	return dara.Prettify(s)
}

func (s ModifyChatappTemplateRequestComponents) GoString() string {
	return s.String()
}

func (s *ModifyChatappTemplateRequestComponents) GetAddSecretRecommendation() *bool {
	return s.AddSecretRecommendation
}

func (s *ModifyChatappTemplateRequestComponents) GetButtons() []*ModifyChatappTemplateRequestComponentsButtons {
	return s.Buttons
}

func (s *ModifyChatappTemplateRequestComponents) GetCaption() *string {
	return s.Caption
}

func (s *ModifyChatappTemplateRequestComponents) GetCards() []*ModifyChatappTemplateRequestComponentsCards {
	return s.Cards
}

func (s *ModifyChatappTemplateRequestComponents) GetCodeExpirationMinutes() *int32 {
	return s.CodeExpirationMinutes
}

func (s *ModifyChatappTemplateRequestComponents) GetDuration() *int32 {
	return s.Duration
}

func (s *ModifyChatappTemplateRequestComponents) GetFileName() *string {
	return s.FileName
}

func (s *ModifyChatappTemplateRequestComponents) GetFileType() *string {
	return s.FileType
}

func (s *ModifyChatappTemplateRequestComponents) GetFormat() *string {
	return s.Format
}

func (s *ModifyChatappTemplateRequestComponents) GetHasExpiration() *bool {
	return s.HasExpiration
}

func (s *ModifyChatappTemplateRequestComponents) GetText() *string {
	return s.Text
}

func (s *ModifyChatappTemplateRequestComponents) GetThumbUrl() *string {
	return s.ThumbUrl
}

func (s *ModifyChatappTemplateRequestComponents) GetType() *string {
	return s.Type
}

func (s *ModifyChatappTemplateRequestComponents) GetUrl() *string {
	return s.Url
}

func (s *ModifyChatappTemplateRequestComponents) SetAddSecretRecommendation(v bool) *ModifyChatappTemplateRequestComponents {
	s.AddSecretRecommendation = &v
	return s
}

func (s *ModifyChatappTemplateRequestComponents) SetButtons(v []*ModifyChatappTemplateRequestComponentsButtons) *ModifyChatappTemplateRequestComponents {
	s.Buttons = v
	return s
}

func (s *ModifyChatappTemplateRequestComponents) SetCaption(v string) *ModifyChatappTemplateRequestComponents {
	s.Caption = &v
	return s
}

func (s *ModifyChatappTemplateRequestComponents) SetCards(v []*ModifyChatappTemplateRequestComponentsCards) *ModifyChatappTemplateRequestComponents {
	s.Cards = v
	return s
}

func (s *ModifyChatappTemplateRequestComponents) SetCodeExpirationMinutes(v int32) *ModifyChatappTemplateRequestComponents {
	s.CodeExpirationMinutes = &v
	return s
}

func (s *ModifyChatappTemplateRequestComponents) SetDuration(v int32) *ModifyChatappTemplateRequestComponents {
	s.Duration = &v
	return s
}

func (s *ModifyChatappTemplateRequestComponents) SetFileName(v string) *ModifyChatappTemplateRequestComponents {
	s.FileName = &v
	return s
}

func (s *ModifyChatappTemplateRequestComponents) SetFileType(v string) *ModifyChatappTemplateRequestComponents {
	s.FileType = &v
	return s
}

func (s *ModifyChatappTemplateRequestComponents) SetFormat(v string) *ModifyChatappTemplateRequestComponents {
	s.Format = &v
	return s
}

func (s *ModifyChatappTemplateRequestComponents) SetHasExpiration(v bool) *ModifyChatappTemplateRequestComponents {
	s.HasExpiration = &v
	return s
}

func (s *ModifyChatappTemplateRequestComponents) SetText(v string) *ModifyChatappTemplateRequestComponents {
	s.Text = &v
	return s
}

func (s *ModifyChatappTemplateRequestComponents) SetThumbUrl(v string) *ModifyChatappTemplateRequestComponents {
	s.ThumbUrl = &v
	return s
}

func (s *ModifyChatappTemplateRequestComponents) SetType(v string) *ModifyChatappTemplateRequestComponents {
	s.Type = &v
	return s
}

func (s *ModifyChatappTemplateRequestComponents) SetUrl(v string) *ModifyChatappTemplateRequestComponents {
	s.Url = &v
	return s
}

func (s *ModifyChatappTemplateRequestComponents) Validate() error {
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

type ModifyChatappTemplateRequestComponentsButtons struct {
	// The button text for the WhatsApp autofill operation. This parameter is required for WhatsApp templates where Category is set to Authentication and Button Type is set to ONE_TAP.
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
	// 293882
	FlowId *string `json:"FlowId,omitempty" xml:"FlowId,omitempty"`
	// Specifies whether the button is a marketing opt-out button. This parameter is valid only for WhatsApp templates where Category is set to Marketing and Button Type is set to QUICK_REPLY. If a customer clicks this button and send control operations are configured on the Chat App Message Service platform, subsequent marketing messages are not sent to the customer.
	//
	// example:
	//
	// false
	IsOptOut *bool `json:"IsOptOut,omitempty" xml:"IsOptOut,omitempty"`
	// The navigation screen. This parameter is required when FlowAction is set to NAVIGATE.
	//
	// example:
	//
	// SIGN_UP
	NavigateScreen *string `json:"NavigateScreen,omitempty" xml:"NavigateScreen,omitempty"`
	// The package name of the application invoked by WhatsApp. This parameter is valid for WhatsApp templates where Category is set to Authentication and Button Type is set to ONE_TAP or ZERO_TAP.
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
	// The signature hash value of the application invoked by WhatsApp. This parameter is valid for WhatsApp templates where Category is set to Authentication and Button Type is set to ONE_TAP or ZERO_TAP.
	//
	// example:
	//
	// kdikie9398k
	SignatureHash *string `json:"SignatureHash,omitempty" xml:"SignatureHash,omitempty"`
	// The applications supported by the ONE_TAP or ZERO_TAP verification code.
	SupportedApps []*ModifyChatappTemplateRequestComponentsButtonsSupportedApps `json:"SupportedApps,omitempty" xml:"SupportedApps,omitempty" type:"Repeated"`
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
	// The button type. Valid values: PHONE_NUMBER (phone number), URL (web page button), and QUICK_REPLY (quick reply).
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

func (s ModifyChatappTemplateRequestComponentsButtons) String() string {
	return dara.Prettify(s)
}

func (s ModifyChatappTemplateRequestComponentsButtons) GoString() string {
	return s.String()
}

func (s *ModifyChatappTemplateRequestComponentsButtons) GetAutofillText() *string {
	return s.AutofillText
}

func (s *ModifyChatappTemplateRequestComponentsButtons) GetCouponCode() *string {
	return s.CouponCode
}

func (s *ModifyChatappTemplateRequestComponentsButtons) GetFlowAction() *string {
	return s.FlowAction
}

func (s *ModifyChatappTemplateRequestComponentsButtons) GetFlowId() *string {
	return s.FlowId
}

func (s *ModifyChatappTemplateRequestComponentsButtons) GetIsOptOut() *bool {
	return s.IsOptOut
}

func (s *ModifyChatappTemplateRequestComponentsButtons) GetNavigateScreen() *string {
	return s.NavigateScreen
}

func (s *ModifyChatappTemplateRequestComponentsButtons) GetPackageName() *string {
	return s.PackageName
}

func (s *ModifyChatappTemplateRequestComponentsButtons) GetPhoneNumber() *string {
	return s.PhoneNumber
}

func (s *ModifyChatappTemplateRequestComponentsButtons) GetSignatureHash() *string {
	return s.SignatureHash
}

func (s *ModifyChatappTemplateRequestComponentsButtons) GetSupportedApps() []*ModifyChatappTemplateRequestComponentsButtonsSupportedApps {
	return s.SupportedApps
}

func (s *ModifyChatappTemplateRequestComponentsButtons) GetText() *string {
	return s.Text
}

func (s *ModifyChatappTemplateRequestComponentsButtons) GetTtlMinutes() *int64 {
	return s.TtlMinutes
}

func (s *ModifyChatappTemplateRequestComponentsButtons) GetType() *string {
	return s.Type
}

func (s *ModifyChatappTemplateRequestComponentsButtons) GetUrl() *string {
	return s.Url
}

func (s *ModifyChatappTemplateRequestComponentsButtons) GetUrlType() *string {
	return s.UrlType
}

func (s *ModifyChatappTemplateRequestComponentsButtons) SetAutofillText(v string) *ModifyChatappTemplateRequestComponentsButtons {
	s.AutofillText = &v
	return s
}

func (s *ModifyChatappTemplateRequestComponentsButtons) SetCouponCode(v string) *ModifyChatappTemplateRequestComponentsButtons {
	s.CouponCode = &v
	return s
}

func (s *ModifyChatappTemplateRequestComponentsButtons) SetFlowAction(v string) *ModifyChatappTemplateRequestComponentsButtons {
	s.FlowAction = &v
	return s
}

func (s *ModifyChatappTemplateRequestComponentsButtons) SetFlowId(v string) *ModifyChatappTemplateRequestComponentsButtons {
	s.FlowId = &v
	return s
}

func (s *ModifyChatappTemplateRequestComponentsButtons) SetIsOptOut(v bool) *ModifyChatappTemplateRequestComponentsButtons {
	s.IsOptOut = &v
	return s
}

func (s *ModifyChatappTemplateRequestComponentsButtons) SetNavigateScreen(v string) *ModifyChatappTemplateRequestComponentsButtons {
	s.NavigateScreen = &v
	return s
}

func (s *ModifyChatappTemplateRequestComponentsButtons) SetPackageName(v string) *ModifyChatappTemplateRequestComponentsButtons {
	s.PackageName = &v
	return s
}

func (s *ModifyChatappTemplateRequestComponentsButtons) SetPhoneNumber(v string) *ModifyChatappTemplateRequestComponentsButtons {
	s.PhoneNumber = &v
	return s
}

func (s *ModifyChatappTemplateRequestComponentsButtons) SetSignatureHash(v string) *ModifyChatappTemplateRequestComponentsButtons {
	s.SignatureHash = &v
	return s
}

func (s *ModifyChatappTemplateRequestComponentsButtons) SetSupportedApps(v []*ModifyChatappTemplateRequestComponentsButtonsSupportedApps) *ModifyChatappTemplateRequestComponentsButtons {
	s.SupportedApps = v
	return s
}

func (s *ModifyChatappTemplateRequestComponentsButtons) SetText(v string) *ModifyChatappTemplateRequestComponentsButtons {
	s.Text = &v
	return s
}

func (s *ModifyChatappTemplateRequestComponentsButtons) SetTtlMinutes(v int64) *ModifyChatappTemplateRequestComponentsButtons {
	s.TtlMinutes = &v
	return s
}

func (s *ModifyChatappTemplateRequestComponentsButtons) SetType(v string) *ModifyChatappTemplateRequestComponentsButtons {
	s.Type = &v
	return s
}

func (s *ModifyChatappTemplateRequestComponentsButtons) SetUrl(v string) *ModifyChatappTemplateRequestComponentsButtons {
	s.Url = &v
	return s
}

func (s *ModifyChatappTemplateRequestComponentsButtons) SetUrlType(v string) *ModifyChatappTemplateRequestComponentsButtons {
	s.UrlType = &v
	return s
}

func (s *ModifyChatappTemplateRequestComponentsButtons) Validate() error {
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

type ModifyChatappTemplateRequestComponentsButtonsSupportedApps struct {
	// The package name of the application invoked by WhatsApp. This parameter is valid for WhatsApp templates where Category is set to Authentication and Button Type is set to ONE_TAP or ZERO_TAP.
	//
	// example:
	//
	// com.aliyun.pack.***
	PackageName *string `json:"PackageName,omitempty" xml:"PackageName,omitempty"`
	// The signature hash value of the application invoked by WhatsApp. This parameter is valid for WhatsApp templates where Category is set to Authentication and Button Type is set to ONE_TAP or ZERO_TAP.
	//
	// example:
	//
	// kdikie9398k
	SignatureHash *string `json:"SignatureHash,omitempty" xml:"SignatureHash,omitempty"`
}

func (s ModifyChatappTemplateRequestComponentsButtonsSupportedApps) String() string {
	return dara.Prettify(s)
}

func (s ModifyChatappTemplateRequestComponentsButtonsSupportedApps) GoString() string {
	return s.String()
}

func (s *ModifyChatappTemplateRequestComponentsButtonsSupportedApps) GetPackageName() *string {
	return s.PackageName
}

func (s *ModifyChatappTemplateRequestComponentsButtonsSupportedApps) GetSignatureHash() *string {
	return s.SignatureHash
}

func (s *ModifyChatappTemplateRequestComponentsButtonsSupportedApps) SetPackageName(v string) *ModifyChatappTemplateRequestComponentsButtonsSupportedApps {
	s.PackageName = &v
	return s
}

func (s *ModifyChatappTemplateRequestComponentsButtonsSupportedApps) SetSignatureHash(v string) *ModifyChatappTemplateRequestComponentsButtonsSupportedApps {
	s.SignatureHash = &v
	return s
}

func (s *ModifyChatappTemplateRequestComponentsButtonsSupportedApps) Validate() error {
	return dara.Validate(s)
}

type ModifyChatappTemplateRequestComponentsCards struct {
	// The list of components in the carousel card.
	//
	// This parameter is required.
	CardComponents []*ModifyChatappTemplateRequestComponentsCardsCardComponents `json:"CardComponents,omitempty" xml:"CardComponents,omitempty" type:"Repeated"`
}

func (s ModifyChatappTemplateRequestComponentsCards) String() string {
	return dara.Prettify(s)
}

func (s ModifyChatappTemplateRequestComponentsCards) GoString() string {
	return s.String()
}

func (s *ModifyChatappTemplateRequestComponentsCards) GetCardComponents() []*ModifyChatappTemplateRequestComponentsCardsCardComponents {
	return s.CardComponents
}

func (s *ModifyChatappTemplateRequestComponentsCards) SetCardComponents(v []*ModifyChatappTemplateRequestComponentsCardsCardComponents) *ModifyChatappTemplateRequestComponentsCards {
	s.CardComponents = v
	return s
}

func (s *ModifyChatappTemplateRequestComponentsCards) Validate() error {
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

type ModifyChatappTemplateRequestComponentsCardsCardComponents struct {
	// The buttons in the carousel card. The button type, name, and order must be consistent across all cards. A maximum of two buttons are allowed per card.
	Buttons []*ModifyChatappTemplateRequestComponentsCardsCardComponentsButtons `json:"Buttons,omitempty" xml:"Buttons,omitempty" type:"Repeated"`
	// The format of the header in the carousel template. Only IMAGE and VIDEO are supported. The header must be consistent across all cards. Valid values: IMAGE (image) and VIDEO (video).
	//
	// example:
	//
	// IMAGE
	Format *string `json:"Format,omitempty" xml:"Format,omitempty"`
	// The body content of the carousel card.
	//
	// example:
	//
	// body
	Text *string `json:"Text,omitempty" xml:"Text,omitempty"`
	// The component type. Valid values: BODY, HEADER, and BUTTONS.
	//
	// This parameter is required.
	//
	// example:
	//
	// HEADER
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
	// The URL of the image or video in the header.
	//
	// example:
	//
	// https://aliyun.com/image.png
	Url *string `json:"Url,omitempty" xml:"Url,omitempty"`
}

func (s ModifyChatappTemplateRequestComponentsCardsCardComponents) String() string {
	return dara.Prettify(s)
}

func (s ModifyChatappTemplateRequestComponentsCardsCardComponents) GoString() string {
	return s.String()
}

func (s *ModifyChatappTemplateRequestComponentsCardsCardComponents) GetButtons() []*ModifyChatappTemplateRequestComponentsCardsCardComponentsButtons {
	return s.Buttons
}

func (s *ModifyChatappTemplateRequestComponentsCardsCardComponents) GetFormat() *string {
	return s.Format
}

func (s *ModifyChatappTemplateRequestComponentsCardsCardComponents) GetText() *string {
	return s.Text
}

func (s *ModifyChatappTemplateRequestComponentsCardsCardComponents) GetType() *string {
	return s.Type
}

func (s *ModifyChatappTemplateRequestComponentsCardsCardComponents) GetUrl() *string {
	return s.Url
}

func (s *ModifyChatappTemplateRequestComponentsCardsCardComponents) SetButtons(v []*ModifyChatappTemplateRequestComponentsCardsCardComponentsButtons) *ModifyChatappTemplateRequestComponentsCardsCardComponents {
	s.Buttons = v
	return s
}

func (s *ModifyChatappTemplateRequestComponentsCardsCardComponents) SetFormat(v string) *ModifyChatappTemplateRequestComponentsCardsCardComponents {
	s.Format = &v
	return s
}

func (s *ModifyChatappTemplateRequestComponentsCardsCardComponents) SetText(v string) *ModifyChatappTemplateRequestComponentsCardsCardComponents {
	s.Text = &v
	return s
}

func (s *ModifyChatappTemplateRequestComponentsCardsCardComponents) SetType(v string) *ModifyChatappTemplateRequestComponentsCardsCardComponents {
	s.Type = &v
	return s
}

func (s *ModifyChatappTemplateRequestComponentsCardsCardComponents) SetUrl(v string) *ModifyChatappTemplateRequestComponentsCardsCardComponents {
	s.Url = &v
	return s
}

func (s *ModifyChatappTemplateRequestComponentsCardsCardComponents) Validate() error {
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

type ModifyChatappTemplateRequestComponentsCardsCardComponentsButtons struct {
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
	// text
	Text *string `json:"Text,omitempty" xml:"Text,omitempty"`
	// The button type of the carousel template. Valid values: URL, PHONE_NUMBER, and QUICK_REPLY.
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
	// https://aliyun.com/image.png
	Url *string `json:"Url,omitempty" xml:"Url,omitempty"`
	// The URL type. Valid values: static and dynamic.
	//
	// example:
	//
	// static
	UrlType *string `json:"UrlType,omitempty" xml:"UrlType,omitempty"`
}

func (s ModifyChatappTemplateRequestComponentsCardsCardComponentsButtons) String() string {
	return dara.Prettify(s)
}

func (s ModifyChatappTemplateRequestComponentsCardsCardComponentsButtons) GoString() string {
	return s.String()
}

func (s *ModifyChatappTemplateRequestComponentsCardsCardComponentsButtons) GetPhoneNumber() *string {
	return s.PhoneNumber
}

func (s *ModifyChatappTemplateRequestComponentsCardsCardComponentsButtons) GetText() *string {
	return s.Text
}

func (s *ModifyChatappTemplateRequestComponentsCardsCardComponentsButtons) GetType() *string {
	return s.Type
}

func (s *ModifyChatappTemplateRequestComponentsCardsCardComponentsButtons) GetUrl() *string {
	return s.Url
}

func (s *ModifyChatappTemplateRequestComponentsCardsCardComponentsButtons) GetUrlType() *string {
	return s.UrlType
}

func (s *ModifyChatappTemplateRequestComponentsCardsCardComponentsButtons) SetPhoneNumber(v string) *ModifyChatappTemplateRequestComponentsCardsCardComponentsButtons {
	s.PhoneNumber = &v
	return s
}

func (s *ModifyChatappTemplateRequestComponentsCardsCardComponentsButtons) SetText(v string) *ModifyChatappTemplateRequestComponentsCardsCardComponentsButtons {
	s.Text = &v
	return s
}

func (s *ModifyChatappTemplateRequestComponentsCardsCardComponentsButtons) SetType(v string) *ModifyChatappTemplateRequestComponentsCardsCardComponentsButtons {
	s.Type = &v
	return s
}

func (s *ModifyChatappTemplateRequestComponentsCardsCardComponentsButtons) SetUrl(v string) *ModifyChatappTemplateRequestComponentsCardsCardComponentsButtons {
	s.Url = &v
	return s
}

func (s *ModifyChatappTemplateRequestComponentsCardsCardComponentsButtons) SetUrlType(v string) *ModifyChatappTemplateRequestComponentsCardsCardComponentsButtons {
	s.UrlType = &v
	return s
}

func (s *ModifyChatappTemplateRequestComponentsCardsCardComponentsButtons) Validate() error {
	return dara.Validate(s)
}
