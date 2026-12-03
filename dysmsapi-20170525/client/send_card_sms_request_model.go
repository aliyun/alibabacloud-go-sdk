// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSendCardSmsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCardObjects(v []*SendCardSmsRequestCardObjects) *SendCardSmsRequest
	GetCardObjects() []*SendCardSmsRequestCardObjects
	SetCardTemplateCode(v string) *SendCardSmsRequest
	GetCardTemplateCode() *string
	SetDigitalTemplateCode(v string) *SendCardSmsRequest
	GetDigitalTemplateCode() *string
	SetDigitalTemplateParam(v string) *SendCardSmsRequest
	GetDigitalTemplateParam() *string
	SetFallbackType(v string) *SendCardSmsRequest
	GetFallbackType() *string
	SetOutId(v string) *SendCardSmsRequest
	GetOutId() *string
	SetSignName(v string) *SendCardSmsRequest
	GetSignName() *string
	SetSmsTemplateCode(v string) *SendCardSmsRequest
	GetSmsTemplateCode() *string
	SetSmsTemplateParam(v string) *SendCardSmsRequest
	GetSmsTemplateParam() *string
	SetSmsUpExtendCode(v string) *SendCardSmsRequest
	GetSmsUpExtendCode() *string
	SetTemplateCode(v string) *SendCardSmsRequest
	GetTemplateCode() *string
	SetTemplateParam(v string) *SendCardSmsRequest
	GetTemplateParam() *string
}

type SendCardSmsRequest struct {
	// The card short message objects.
	//
	// This parameter is required.
	//
	// example:
	//
	// SendCardSms
	CardObjects []*SendCardSmsRequestCardObjects `json:"CardObjects,omitempty" xml:"CardObjects,omitempty" type:"Repeated"`
	// The card short message template code. Select an approved card short message template code on the [Template management](https://dysms.console.aliyun.com/domestic/card) page under **Card SMS*	- in the console.
	//
	// This parameter is required.
	//
	// example:
	//
	// CARD_SMS_70
	CardTemplateCode *string `json:"CardTemplateCode,omitempty" xml:"CardTemplateCode,omitempty"`
	// The template code for the fallback digital short message. This parameter is required when **FallbackType*	- is set to **DIGITALSMS*	- for falling back to a digital short message.
	//
	// You can view the digital short message template list on the [Template management](https://dysms.console.aliyun.com/domestic/digit) page under **Digital SMS*	- in the console.
	//
	// >The template must have been added and passed the review.
	//
	// example:
	//
	// DIGITAL_SMS_31359****
	DigitalTemplateCode *string `json:"DigitalTemplateCode,omitempty" xml:"DigitalTemplateCode,omitempty"`
	// The actual values of the template variables in the fallback digital short message template. This parameter is required when the digital short message template specified by **DigitalTemplateCode*	- contains variables.
	//
	// >If the JSON string needs to contain line breaks, follow the standard JSON protocol.
	//
	// example:
	//
	// {"msg","xxxd"}
	DigitalTemplateParam *string `json:"DigitalTemplateParam,omitempty" xml:"DigitalTemplateParam,omitempty"`
	// The fallback type. Valid values:
	//
	// - **SMS**: falls back to a text short message for phone numbers that do not support card short messages.
	//
	// - **DIGITALSMS**: falls back to a digital short message for phone numbers that do not support card short messages.
	//
	// - **NONE**: no fallback.
	//
	// This parameter is required.
	//
	// example:
	//
	// SMS
	FallbackType *string `json:"FallbackType,omitempty" xml:"FallbackType,omitempty"`
	// The ID reserved for the caller.
	//
	// example:
	//
	// 38d76c9b-4a9a-4c89-afae-61fd8e0e****
	OutId *string `json:"OutId,omitempty" xml:"OutId,omitempty"`
	// The SMS signature name. You can call the [QuerySmsSignList](https://help.aliyun.com/document_detail/419282.html) operation to query the signatures that are created for the current account or view the signature list in the [SMS console](https://dysms.console.aliyun.com/domestic/text/sign).
	//
	// >The signature must have passed the review.
	//
	// This parameter is required.
	//
	// example:
	//
	// China Telecom.
	SignName *string `json:"SignName,omitempty" xml:"SignName,omitempty"`
	// The template code for the fallback text short message. This parameter is required when **FallbackType*	- is set to **SMS*	- for falling back to a text short message.
	//
	// You can call the [QuerySmsTemplateList](https://help.aliyun.com/document_detail/419288.html) operation to query the templates that are created for the current account or view the template list in the [SMS console](https://dysms.console.aliyun.com/domestic/text/template).
	//
	// >The template must have been added and passed the review.
	//
	// example:
	//
	// SMS_48068****
	SmsTemplateCode *string `json:"SmsTemplateCode,omitempty" xml:"SmsTemplateCode,omitempty"`
	// The actual values of the template variables in the fallback text short message template. This parameter is required when the text short message template specified by **SmsTemplateCode*	- contains variables.
	//
	// >If the JSON string needs to contain line breaks, follow the standard JSON protocol.
	//
	// example:
	//
	// {"jifen":"points"}
	SmsTemplateParam *string `json:"SmsTemplateParam,omitempty" xml:"SmsTemplateParam,omitempty"`
	// The uplink short message extension code. Uplink short messages are messages sent to a telecommunications service provider to subscribe to a service, complete a query, or handle a business. Uplink short messages are charged based on the standard SMS rates of the carrier.
	//
	// >Ignore this field if you do not have the preceding requirements.
	//
	// example:
	//
	// 1
	SmsUpExtendCode *string `json:"SmsUpExtendCode,omitempty" xml:"SmsUpExtendCode,omitempty"`
	// The template code for custom message content.
	//
	// Custom content is delivered to the terminal in the format of the selected text short message template plus the card parsing link. Log on to the [SMS console](https://dysms.console.aliyun.com/overview), select **Domestic Messages*	- or **International/Hong Kong, Macao, and Taiwan Messages**, and view the **Template CODE*	- on the **Template Management*	- tab.
	//
	// > - The template code must have been added and passed the review. When sending international/Hong Kong, Macao, and Taiwan messages, use the corresponding international/Hong Kong, Macao, and Taiwan SMS template.
	//
	// > - Example: If the selected text short message template content is "You have a message to check" and the card parsing link is `1*.cn/2**d`, the final delivered content is `You have a message to check 1*.cn/2**d`. Test and control the character count before sending.
	//
	// example:
	//
	// SMS_2322****
	TemplateCode *string `json:"TemplateCode,omitempty" xml:"TemplateCode,omitempty"`
	// The actual values of the template variables in the custom message content template. This parameter is required when the SMS template specified by **TemplateCode*	- contains variables.
	//
	// >If the JSON string needs to contain line breaks, follow the standard JSON protocol.
	//
	// example:
	//
	// {
	//
	//       "code": "1111"
	//
	// }
	TemplateParam *string `json:"TemplateParam,omitempty" xml:"TemplateParam,omitempty"`
}

func (s SendCardSmsRequest) String() string {
	return dara.Prettify(s)
}

func (s SendCardSmsRequest) GoString() string {
	return s.String()
}

func (s *SendCardSmsRequest) GetCardObjects() []*SendCardSmsRequestCardObjects {
	return s.CardObjects
}

func (s *SendCardSmsRequest) GetCardTemplateCode() *string {
	return s.CardTemplateCode
}

func (s *SendCardSmsRequest) GetDigitalTemplateCode() *string {
	return s.DigitalTemplateCode
}

func (s *SendCardSmsRequest) GetDigitalTemplateParam() *string {
	return s.DigitalTemplateParam
}

func (s *SendCardSmsRequest) GetFallbackType() *string {
	return s.FallbackType
}

func (s *SendCardSmsRequest) GetOutId() *string {
	return s.OutId
}

func (s *SendCardSmsRequest) GetSignName() *string {
	return s.SignName
}

func (s *SendCardSmsRequest) GetSmsTemplateCode() *string {
	return s.SmsTemplateCode
}

func (s *SendCardSmsRequest) GetSmsTemplateParam() *string {
	return s.SmsTemplateParam
}

func (s *SendCardSmsRequest) GetSmsUpExtendCode() *string {
	return s.SmsUpExtendCode
}

func (s *SendCardSmsRequest) GetTemplateCode() *string {
	return s.TemplateCode
}

func (s *SendCardSmsRequest) GetTemplateParam() *string {
	return s.TemplateParam
}

func (s *SendCardSmsRequest) SetCardObjects(v []*SendCardSmsRequestCardObjects) *SendCardSmsRequest {
	s.CardObjects = v
	return s
}

func (s *SendCardSmsRequest) SetCardTemplateCode(v string) *SendCardSmsRequest {
	s.CardTemplateCode = &v
	return s
}

func (s *SendCardSmsRequest) SetDigitalTemplateCode(v string) *SendCardSmsRequest {
	s.DigitalTemplateCode = &v
	return s
}

func (s *SendCardSmsRequest) SetDigitalTemplateParam(v string) *SendCardSmsRequest {
	s.DigitalTemplateParam = &v
	return s
}

func (s *SendCardSmsRequest) SetFallbackType(v string) *SendCardSmsRequest {
	s.FallbackType = &v
	return s
}

func (s *SendCardSmsRequest) SetOutId(v string) *SendCardSmsRequest {
	s.OutId = &v
	return s
}

func (s *SendCardSmsRequest) SetSignName(v string) *SendCardSmsRequest {
	s.SignName = &v
	return s
}

func (s *SendCardSmsRequest) SetSmsTemplateCode(v string) *SendCardSmsRequest {
	s.SmsTemplateCode = &v
	return s
}

func (s *SendCardSmsRequest) SetSmsTemplateParam(v string) *SendCardSmsRequest {
	s.SmsTemplateParam = &v
	return s
}

func (s *SendCardSmsRequest) SetSmsUpExtendCode(v string) *SendCardSmsRequest {
	s.SmsUpExtendCode = &v
	return s
}

func (s *SendCardSmsRequest) SetTemplateCode(v string) *SendCardSmsRequest {
	s.TemplateCode = &v
	return s
}

func (s *SendCardSmsRequest) SetTemplateParam(v string) *SendCardSmsRequest {
	s.TemplateParam = &v
	return s
}

func (s *SendCardSmsRequest) Validate() error {
	if s.CardObjects != nil {
		for _, item := range s.CardObjects {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type SendCardSmsRequestCardObjects struct {
	// The redirect URL when rendering fails.
	//
	// example:
	//
	// https://alibaba.com
	CustomUrl *string `json:"customUrl,omitempty" xml:"customUrl,omitempty"`
	// The dynamic parameters. Dynamic parameter variables do not require ${}.
	//
	// example:
	//
	// {"param3":"John3","param1":"John","param2":"John2"}
	DyncParams *string `json:"dyncParams,omitempty" xml:"dyncParams,omitempty"`
	// The phone number that receives the card short message.
	//
	// example:
	//
	// 1390000****
	Mobile *string `json:"mobile,omitempty" xml:"mobile,omitempty"`
}

func (s SendCardSmsRequestCardObjects) String() string {
	return dara.Prettify(s)
}

func (s SendCardSmsRequestCardObjects) GoString() string {
	return s.String()
}

func (s *SendCardSmsRequestCardObjects) GetCustomUrl() *string {
	return s.CustomUrl
}

func (s *SendCardSmsRequestCardObjects) GetDyncParams() *string {
	return s.DyncParams
}

func (s *SendCardSmsRequestCardObjects) GetMobile() *string {
	return s.Mobile
}

func (s *SendCardSmsRequestCardObjects) SetCustomUrl(v string) *SendCardSmsRequestCardObjects {
	s.CustomUrl = &v
	return s
}

func (s *SendCardSmsRequestCardObjects) SetDyncParams(v string) *SendCardSmsRequestCardObjects {
	s.DyncParams = &v
	return s
}

func (s *SendCardSmsRequestCardObjects) SetMobile(v string) *SendCardSmsRequestCardObjects {
	s.Mobile = &v
	return s
}

func (s *SendCardSmsRequestCardObjects) Validate() error {
	return dara.Validate(s)
}
