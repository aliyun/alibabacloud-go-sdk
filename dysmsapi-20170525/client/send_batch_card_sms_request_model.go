// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSendBatchCardSmsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCardTemplateCode(v string) *SendBatchCardSmsRequest
	GetCardTemplateCode() *string
	SetCardTemplateParamJson(v string) *SendBatchCardSmsRequest
	GetCardTemplateParamJson() *string
	SetDigitalTemplateCode(v string) *SendBatchCardSmsRequest
	GetDigitalTemplateCode() *string
	SetDigitalTemplateParamJson(v string) *SendBatchCardSmsRequest
	GetDigitalTemplateParamJson() *string
	SetFallbackType(v string) *SendBatchCardSmsRequest
	GetFallbackType() *string
	SetOutId(v string) *SendBatchCardSmsRequest
	GetOutId() *string
	SetPhoneNumberJson(v string) *SendBatchCardSmsRequest
	GetPhoneNumberJson() *string
	SetSignNameJson(v string) *SendBatchCardSmsRequest
	GetSignNameJson() *string
	SetSmsTemplateCode(v string) *SendBatchCardSmsRequest
	GetSmsTemplateCode() *string
	SetSmsTemplateParamJson(v string) *SendBatchCardSmsRequest
	GetSmsTemplateParamJson() *string
	SetSmsUpExtendCodeJson(v string) *SendBatchCardSmsRequest
	GetSmsUpExtendCodeJson() *string
	SetTemplateCode(v string) *SendBatchCardSmsRequest
	GetTemplateCode() *string
	SetTemplateParamJson(v string) *SendBatchCardSmsRequest
	GetTemplateParamJson() *string
}

type SendBatchCardSmsRequest struct {
	// The code of the card message template. On the **Card Message*	- [Template Management](https://dysms.console.aliyun.com/domestic/card) page in the console, select a card message template code that has **passed the review**.
	//
	// This parameter is required.
	//
	// example:
	//
	// CARD_SMS_3**5
	CardTemplateCode *string `json:"CardTemplateCode,omitempty" xml:"CardTemplateCode,omitempty"`
	// The actual values of the variables in the card message template. This parameter is required when the **CardTemplateCode*	- card message template contains variables.
	//
	// >If the JSON contains line breaks, process them according to the standard JSON protocol.
	//
	// example:
	//
	// [{"customurl":"http://www.alibaba.com","dyncParams":"{"a":"hello","b":"world"}"}]
	CardTemplateParamJson *string `json:"CardTemplateParamJson,omitempty" xml:"CardTemplateParamJson,omitempty"`
	// The code of the fallback digital message template. This parameter is required when **FallbackType*	- is set to **DIGITALSMS*	- for fallback to digital messages.
	//
	// You can view the digital message template list on the **Domestic Digital Message*	- [Template Management](https://dysms.console.aliyun.com/domestic/digit) page in the console.
	//
	// >The template must be added and approved.
	//
	// example:
	//
	// DIGITAL_SMS_23408****
	DigitalTemplateCode *string `json:"DigitalTemplateCode,omitempty" xml:"DigitalTemplateCode,omitempty"`
	// The actual values of the variables in the digital message template. This parameter is required when the **DigitalTemplateCode*	- fallback digital message template contains variables.
	//
	// >If the JSON contains line breaks, process them according to the standard JSON protocol.
	//
	// example:
	//
	// [{"a":1,"b":2},{"a":9,"b":8}]
	DigitalTemplateParamJson *string `json:"DigitalTemplateParamJson,omitempty" xml:"DigitalTemplateParamJson,omitempty"`
	// The fallback type. Valid values:
	//
	// - **SMS**: Falls back to text messages for phone numbers that do not support card messages.
	//
	// - **DIGITALSMS**: Falls back to digital messages for phone numbers that do not support card messages.
	//
	// - **NONE**: No fallback is required.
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
	// 16545681783595370
	OutId *string `json:"OutId,omitempty" xml:"OutId,omitempty"`
	// The phone numbers to receive the messages.
	//
	// This parameter is required.
	//
	// example:
	//
	// ["1390000****","1370000****"]
	PhoneNumberJson *string `json:"PhoneNumberJson,omitempty" xml:"PhoneNumberJson,omitempty"`
	// The signature names for the messages.
	//
	// You can call the [QuerySmsSignList](https://help.aliyun.com/document_detail/419282.html) operation to query signatures applied for under the current account, or view the signature list in the [SMS Service console](https://dysms.console.aliyun.com/domestic/text/sign).
	//
	// >The signatures must be added and approved. The number of signatures must be the same as the number of phone numbers, and they must correspond one-to-one.
	//
	// This parameter is required.
	//
	// example:
	//
	// ["Alibaba Cloud","Alibaba"]
	SignNameJson *string `json:"SignNameJson,omitempty" xml:"SignNameJson,omitempty"`
	// The code of the fallback text message template. This parameter is required when **FallbackType*	- is set to **SMS*	- for fallback to text messages.
	//
	// You can call the [QuerySmsTemplateList](https://help.aliyun.com/document_detail/419288.html) operation to query templates applied for under the current account, or view the template list in the [SMS Service console](https://dysms.console.aliyun.com/domestic/text/template).
	//
	// >The template must be added and approved.
	//
	// example:
	//
	// SMS_23425****
	SmsTemplateCode *string `json:"SmsTemplateCode,omitempty" xml:"SmsTemplateCode,omitempty"`
	// The actual values of the variables in the text message template. This parameter is required when the **SmsTemplateCode*	- fallback text message template contains variables.
	//
	// >If the JSON contains line breaks, process them according to the standard JSON protocol.
	//
	// example:
	//
	// [{"a":1,"b":2},{"a":9,"b":8}]
	SmsTemplateParamJson *string `json:"SmsTemplateParamJson,omitempty" xml:"SmsTemplateParamJson,omitempty"`
	// The upstream message extension code.
	//
	// example:
	//
	// [\"6\",\"6\"]
	SmsUpExtendCodeJson *string `json:"SmsUpExtendCodeJson,omitempty" xml:"SmsUpExtendCodeJson,omitempty"`
	// The code of the custom content template.
	//
	// The custom content is sent to the terminal in the format of the selected text message template plus the card parsing link. Log on to the [SMS Service console](https://dysms.console.aliyun.com/overview), select **Domestic Messages*	- or **International/Hong Kong, Macao, and Taiwan Messages**, and view the **Template CODE*	- on the **Template Management*	- page.
	//
	// > - The template must be added and approved. When sending international/Hong Kong, Macao, and Taiwan messages, use the corresponding international message template.
	//
	// > - For example, if the selected text message template content is: You have a message to view, and the card parsing link is: `1*.cn/2**d`, the final delivered content is: `You have a message to view 1*.cn/2**d`. Test and control the character count before sending.
	//
	// example:
	//
	// SMS_20375****
	TemplateCode *string `json:"TemplateCode,omitempty" xml:"TemplateCode,omitempty"`
	// The actual values of the variables in the custom content template. This parameter is required when the **TemplateCode*	- contains a message template with variables.
	//
	// > - If the JSON contains line breaks, process them according to the standard JSON protocol.
	//
	// > - The number of template variable values must be the same as the number of phone numbers and signatures, and they must correspond one-to-one. This indicates that the message with the corresponding signature is sent to the specified phone number, and the variables in the message template are replaced with the corresponding values.
	//
	// example:
	//
	// [{"name":"TemplateParamJson"},{"name":"TemplateParamJson"}]
	TemplateParamJson *string `json:"TemplateParamJson,omitempty" xml:"TemplateParamJson,omitempty"`
}

func (s SendBatchCardSmsRequest) String() string {
	return dara.Prettify(s)
}

func (s SendBatchCardSmsRequest) GoString() string {
	return s.String()
}

func (s *SendBatchCardSmsRequest) GetCardTemplateCode() *string {
	return s.CardTemplateCode
}

func (s *SendBatchCardSmsRequest) GetCardTemplateParamJson() *string {
	return s.CardTemplateParamJson
}

func (s *SendBatchCardSmsRequest) GetDigitalTemplateCode() *string {
	return s.DigitalTemplateCode
}

func (s *SendBatchCardSmsRequest) GetDigitalTemplateParamJson() *string {
	return s.DigitalTemplateParamJson
}

func (s *SendBatchCardSmsRequest) GetFallbackType() *string {
	return s.FallbackType
}

func (s *SendBatchCardSmsRequest) GetOutId() *string {
	return s.OutId
}

func (s *SendBatchCardSmsRequest) GetPhoneNumberJson() *string {
	return s.PhoneNumberJson
}

func (s *SendBatchCardSmsRequest) GetSignNameJson() *string {
	return s.SignNameJson
}

func (s *SendBatchCardSmsRequest) GetSmsTemplateCode() *string {
	return s.SmsTemplateCode
}

func (s *SendBatchCardSmsRequest) GetSmsTemplateParamJson() *string {
	return s.SmsTemplateParamJson
}

func (s *SendBatchCardSmsRequest) GetSmsUpExtendCodeJson() *string {
	return s.SmsUpExtendCodeJson
}

func (s *SendBatchCardSmsRequest) GetTemplateCode() *string {
	return s.TemplateCode
}

func (s *SendBatchCardSmsRequest) GetTemplateParamJson() *string {
	return s.TemplateParamJson
}

func (s *SendBatchCardSmsRequest) SetCardTemplateCode(v string) *SendBatchCardSmsRequest {
	s.CardTemplateCode = &v
	return s
}

func (s *SendBatchCardSmsRequest) SetCardTemplateParamJson(v string) *SendBatchCardSmsRequest {
	s.CardTemplateParamJson = &v
	return s
}

func (s *SendBatchCardSmsRequest) SetDigitalTemplateCode(v string) *SendBatchCardSmsRequest {
	s.DigitalTemplateCode = &v
	return s
}

func (s *SendBatchCardSmsRequest) SetDigitalTemplateParamJson(v string) *SendBatchCardSmsRequest {
	s.DigitalTemplateParamJson = &v
	return s
}

func (s *SendBatchCardSmsRequest) SetFallbackType(v string) *SendBatchCardSmsRequest {
	s.FallbackType = &v
	return s
}

func (s *SendBatchCardSmsRequest) SetOutId(v string) *SendBatchCardSmsRequest {
	s.OutId = &v
	return s
}

func (s *SendBatchCardSmsRequest) SetPhoneNumberJson(v string) *SendBatchCardSmsRequest {
	s.PhoneNumberJson = &v
	return s
}

func (s *SendBatchCardSmsRequest) SetSignNameJson(v string) *SendBatchCardSmsRequest {
	s.SignNameJson = &v
	return s
}

func (s *SendBatchCardSmsRequest) SetSmsTemplateCode(v string) *SendBatchCardSmsRequest {
	s.SmsTemplateCode = &v
	return s
}

func (s *SendBatchCardSmsRequest) SetSmsTemplateParamJson(v string) *SendBatchCardSmsRequest {
	s.SmsTemplateParamJson = &v
	return s
}

func (s *SendBatchCardSmsRequest) SetSmsUpExtendCodeJson(v string) *SendBatchCardSmsRequest {
	s.SmsUpExtendCodeJson = &v
	return s
}

func (s *SendBatchCardSmsRequest) SetTemplateCode(v string) *SendBatchCardSmsRequest {
	s.TemplateCode = &v
	return s
}

func (s *SendBatchCardSmsRequest) SetTemplateParamJson(v string) *SendBatchCardSmsRequest {
	s.TemplateParamJson = &v
	return s
}

func (s *SendBatchCardSmsRequest) Validate() error {
	return dara.Validate(s)
}
