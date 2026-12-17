// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSendMessageWithTemplateRequest interface {
	dara.Model
	String() string
	GoString() string
	SetChannelId(v string) *SendMessageWithTemplateRequest
	GetChannelId() *string
	SetFrom(v string) *SendMessageWithTemplateRequest
	GetFrom() *string
	SetSmsUpExtendCode(v string) *SendMessageWithTemplateRequest
	GetSmsUpExtendCode() *string
	SetTemplateCode(v string) *SendMessageWithTemplateRequest
	GetTemplateCode() *string
	SetTemplateParam(v string) *SendMessageWithTemplateRequest
	GetTemplateParam() *string
	SetTo(v string) *SendMessageWithTemplateRequest
	GetTo() *string
	SetValidityPeriod(v int64) *SendMessageWithTemplateRequest
	GetValidityPeriod() *int64
}

type SendMessageWithTemplateRequest struct {
	// The channel ID.
	//
	// example:
	//
	// 5739
	ChannelId *string `json:"ChannelId,omitempty" xml:"ChannelId,omitempty"`
	// The sender identifier. Specify the name of the text message signature. You can log on to the [Short Message Service console](https://sms-intl.console.aliyun.com/overview), choose **Send to Chinese Mainland*	- > **Signatures**, and view the signature name in the signature list.
	//
	// This parameter is required.
	//
	// example:
	//
	// Alicloud321
	From *string `json:"From,omitempty" xml:"From,omitempty"`
	// The extension code for upstream text messages.
	//
	// example:
	//
	// 90999
	SmsUpExtendCode *string `json:"SmsUpExtendCode,omitempty" xml:"SmsUpExtendCode,omitempty"`
	// The code of the text message template. You can log on to the [Short Message Service console](https://sms-intl.console.aliyun.com/overview), choose **Send to Chinese Mainland*	- > **Message Templates**, and view the template code in the template list.
	//
	// This parameter is required.
	//
	// example:
	//
	// SMS_****
	TemplateCode *string `json:"TemplateCode,omitempty" xml:"TemplateCode,omitempty"`
	// The actual values of the variables in the text message template. This parameter is required if the template contains variables.
	//
	// example:
	//
	// {"code":"1234","product":"ytx"}
	TemplateParam *string `json:"TemplateParam,omitempty" xml:"TemplateParam,omitempty"`
	// The phone number of the recipient. Format: country code + phone number. Example: 861503871\*\*\*\*.
	//
	// For more information about country codes, see [Dialing codes](https://www.alibabacloud.com/help/zh/short-message-service/latest/dialing-codes).
	//
	// This parameter is required.
	//
	// example:
	//
	// 861503871****
	To *string `json:"To,omitempty" xml:"To,omitempty"`
	// The validity period of the text message.
	//
	// example:
	//
	// 1
	ValidityPeriod *int64 `json:"ValidityPeriod,omitempty" xml:"ValidityPeriod,omitempty"`
}

func (s SendMessageWithTemplateRequest) String() string {
	return dara.Prettify(s)
}

func (s SendMessageWithTemplateRequest) GoString() string {
	return s.String()
}

func (s *SendMessageWithTemplateRequest) GetChannelId() *string {
	return s.ChannelId
}

func (s *SendMessageWithTemplateRequest) GetFrom() *string {
	return s.From
}

func (s *SendMessageWithTemplateRequest) GetSmsUpExtendCode() *string {
	return s.SmsUpExtendCode
}

func (s *SendMessageWithTemplateRequest) GetTemplateCode() *string {
	return s.TemplateCode
}

func (s *SendMessageWithTemplateRequest) GetTemplateParam() *string {
	return s.TemplateParam
}

func (s *SendMessageWithTemplateRequest) GetTo() *string {
	return s.To
}

func (s *SendMessageWithTemplateRequest) GetValidityPeriod() *int64 {
	return s.ValidityPeriod
}

func (s *SendMessageWithTemplateRequest) SetChannelId(v string) *SendMessageWithTemplateRequest {
	s.ChannelId = &v
	return s
}

func (s *SendMessageWithTemplateRequest) SetFrom(v string) *SendMessageWithTemplateRequest {
	s.From = &v
	return s
}

func (s *SendMessageWithTemplateRequest) SetSmsUpExtendCode(v string) *SendMessageWithTemplateRequest {
	s.SmsUpExtendCode = &v
	return s
}

func (s *SendMessageWithTemplateRequest) SetTemplateCode(v string) *SendMessageWithTemplateRequest {
	s.TemplateCode = &v
	return s
}

func (s *SendMessageWithTemplateRequest) SetTemplateParam(v string) *SendMessageWithTemplateRequest {
	s.TemplateParam = &v
	return s
}

func (s *SendMessageWithTemplateRequest) SetTo(v string) *SendMessageWithTemplateRequest {
	s.To = &v
	return s
}

func (s *SendMessageWithTemplateRequest) SetValidityPeriod(v int64) *SendMessageWithTemplateRequest {
	s.ValidityPeriod = &v
	return s
}

func (s *SendMessageWithTemplateRequest) Validate() error {
	return dara.Validate(s)
}
