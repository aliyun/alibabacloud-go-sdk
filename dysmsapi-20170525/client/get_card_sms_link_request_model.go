// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetCardSmsLinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCardCodeType(v int32) *GetCardSmsLinkRequest
	GetCardCodeType() *int32
	SetCardLinkType(v int32) *GetCardSmsLinkRequest
	GetCardLinkType() *int32
	SetCardTemplateCode(v string) *GetCardSmsLinkRequest
	GetCardTemplateCode() *string
	SetCardTemplateParamJson(v string) *GetCardSmsLinkRequest
	GetCardTemplateParamJson() *string
	SetCustomShortCodeJson(v string) *GetCardSmsLinkRequest
	GetCustomShortCodeJson() *string
	SetDomain(v string) *GetCardSmsLinkRequest
	GetDomain() *string
	SetOutId(v string) *GetCardSmsLinkRequest
	GetOutId() *string
	SetPhoneNumberJson(v string) *GetCardSmsLinkRequest
	GetPhoneNumberJson() *string
	SetSignNameJson(v string) *GetCardSmsLinkRequest
	GetSignNameJson() *string
}

type GetCardSmsLinkRequest struct {
	// The encoding type of the short link for the card message. Valid values:
	//
	// - 1: mass messaging
	//
	// - 2: personalized messaging
	//
	// example:
	//
	// 2
	CardCodeType *int32 `json:"CardCodeType,omitempty" xml:"CardCodeType,omitempty"`
	// The type of the short link for the card message. Valid values:
	//
	// - 1: standard generated short code
	//
	// - 2: custom generated short code
	//
	// > If **CardLinkType*	- is not specified, the default value is the standard generated short code. To generate a custom short code, contact Alibaba Cloud operations personnel for registration.
	//
	// example:
	//
	// 1
	CardLinkType *int32 `json:"CardLinkType,omitempty" xml:"CardLinkType,omitempty"`
	// The code of the card message template. Select an approved card message template code on the [Card Messages > Template Management](https://dysms.console.aliyun.com/domestic/card) page in the console.
	//
	// This parameter is required.
	//
	// example:
	//
	// CARD_SMS_****
	CardTemplateCode *string `json:"CardTemplateCode,omitempty" xml:"CardTemplateCode,omitempty"`
	// The dynamic parameters of the card message.
	//
	// example:
	//
	// [{"customUrl":"https://alibaba.com","dyncParams": "{\"dynamicParamKey\":\"dynamicParamValue\"}"},{"customUrl":"https://alibaba.com","dyncParams": "{\"dynamicParamKey\":\"dynamicParamValue\"}"}]
	CardTemplateParamJson *string `json:"CardTemplateParamJson,omitempty" xml:"CardTemplateParamJson,omitempty"`
	// The custom short code. The length must be 4 to 8 characters and can contain only digits and letters.
	//
	// > This parameter is required when the generation type is custom generated short code.
	//
	// example:
	//
	// abCde
	CustomShortCodeJson *string `json:"CustomShortCodeJson,omitempty" xml:"CustomShortCodeJson,omitempty"`
	// The short link domain name assigned to the sending account, which must be registered in advance.
	//
	// > - When **CardLinkType*	- is set to **2**, the **Domain*	- parameter is required.
	//
	// > - If the **Domain*	- parameter is not specified, the system default domain name is used. The length cannot exceed 100 characters.
	//
	// example:
	//
	// xxx.com
	Domain *string `json:"Domain,omitempty" xml:"Domain,omitempty"`
	// The extended field for the external ID.
	//
	// example:
	//
	// BC20220608102511660860762****
	OutId *string `json:"OutId,omitempty" xml:"OutId,omitempty"`
	// The mobile phone number, user ID, or internal system identifier.
	//
	// > - A maximum of 10,000 mobile phone numbers are supported.
	//
	// > - You can also use a custom identifier, which cannot exceed 60 characters in length.
	//
	// > - For OPPO templates, you can apply for a maximum of 10 at a time.
	//
	// example:
	//
	// [\"1390000****
	//
	// \",\"1370000****
	//
	// \"]
	PhoneNumberJson *string `json:"PhoneNumberJson,omitempty" xml:"PhoneNumberJson,omitempty"`
	// The name of the text message signature.
	//
	// You can view the signature name in the **Signature Name*	- column on the [Domestic Messages > Signature Management](https://dysms.console.aliyun.com/domestic/text/sign) tab in the console. You can also call the [QuerySmsSignList](https://www.alibabacloud.com/help/en/sms/developer-reference/api-dysmsapi-2017-05-25-querysmssignlist) operation to query the text message signature name.
	//
	// > The signature must be added and approved. The number of signatures must be the same as the number of mobile phone numbers, and the signatures must correspond to the mobile phone numbers one by one.
	//
	// This parameter is required.
	//
	// example:
	//
	// ["Alibaba Cloud", "Alibaba Cloud 2"]
	SignNameJson *string `json:"SignNameJson,omitempty" xml:"SignNameJson,omitempty"`
}

func (s GetCardSmsLinkRequest) String() string {
	return dara.Prettify(s)
}

func (s GetCardSmsLinkRequest) GoString() string {
	return s.String()
}

func (s *GetCardSmsLinkRequest) GetCardCodeType() *int32 {
	return s.CardCodeType
}

func (s *GetCardSmsLinkRequest) GetCardLinkType() *int32 {
	return s.CardLinkType
}

func (s *GetCardSmsLinkRequest) GetCardTemplateCode() *string {
	return s.CardTemplateCode
}

func (s *GetCardSmsLinkRequest) GetCardTemplateParamJson() *string {
	return s.CardTemplateParamJson
}

func (s *GetCardSmsLinkRequest) GetCustomShortCodeJson() *string {
	return s.CustomShortCodeJson
}

func (s *GetCardSmsLinkRequest) GetDomain() *string {
	return s.Domain
}

func (s *GetCardSmsLinkRequest) GetOutId() *string {
	return s.OutId
}

func (s *GetCardSmsLinkRequest) GetPhoneNumberJson() *string {
	return s.PhoneNumberJson
}

func (s *GetCardSmsLinkRequest) GetSignNameJson() *string {
	return s.SignNameJson
}

func (s *GetCardSmsLinkRequest) SetCardCodeType(v int32) *GetCardSmsLinkRequest {
	s.CardCodeType = &v
	return s
}

func (s *GetCardSmsLinkRequest) SetCardLinkType(v int32) *GetCardSmsLinkRequest {
	s.CardLinkType = &v
	return s
}

func (s *GetCardSmsLinkRequest) SetCardTemplateCode(v string) *GetCardSmsLinkRequest {
	s.CardTemplateCode = &v
	return s
}

func (s *GetCardSmsLinkRequest) SetCardTemplateParamJson(v string) *GetCardSmsLinkRequest {
	s.CardTemplateParamJson = &v
	return s
}

func (s *GetCardSmsLinkRequest) SetCustomShortCodeJson(v string) *GetCardSmsLinkRequest {
	s.CustomShortCodeJson = &v
	return s
}

func (s *GetCardSmsLinkRequest) SetDomain(v string) *GetCardSmsLinkRequest {
	s.Domain = &v
	return s
}

func (s *GetCardSmsLinkRequest) SetOutId(v string) *GetCardSmsLinkRequest {
	s.OutId = &v
	return s
}

func (s *GetCardSmsLinkRequest) SetPhoneNumberJson(v string) *GetCardSmsLinkRequest {
	s.PhoneNumberJson = &v
	return s
}

func (s *GetCardSmsLinkRequest) SetSignNameJson(v string) *GetCardSmsLinkRequest {
	s.SignNameJson = &v
	return s
}

func (s *GetCardSmsLinkRequest) Validate() error {
	return dara.Validate(s)
}
