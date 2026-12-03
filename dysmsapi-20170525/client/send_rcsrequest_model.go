// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSendRCSRequest interface {
	dara.Model
	String() string
	GoString() string
	SetFallbackStrategy(v string) *SendRCSRequest
	GetFallbackStrategy() *string
	SetOutId(v string) *SendRCSRequest
	GetOutId() *string
	SetPhoneNumbers(v string) *SendRCSRequest
	GetPhoneNumbers() *string
	SetSignName(v string) *SendRCSRequest
	GetSignName() *string
	SetTemplateCode(v string) *SendRCSRequest
	GetTemplateCode() *string
	SetTemplateParam(v string) *SendRCSRequest
	GetTemplateParam() *string
}

type SendRCSRequest struct {
	// The fallback configuration for 5G messages. Pass a JSON string to specify the time threshold, target template, and template variables for falling back to text messages.
	//
	// If `FallbackStrategy` is omitted, the message does not fall back to a text message after a 5G message sending failure.
	//
	// - `fallbackTimeThreshold` (Object, optional): The fallback time threshold. If `FallbackStrategy` is passed but this field is omitted, the default relative time of 120 minutes is used. If this field is passed, both `type` and `value` are required.
	//
	//   - `type` (String): Set to `RELATIVE` for relative time, or `ABSOLUTE` for absolute time.
	//
	//   - `value`: If `type` is `RELATIVE`, pass an integer from 1 to 4320, in minutes. If `type` is `ABSOLUTE`, pass a string in the `yyyy-MM-dd HH:mm:ss` format.
	//
	// - `fallbackPolicies` (Array, required): The fallback policies. The current list length must be 1. List elements contain the following fields:
	//
	//   - `priority` (Integer, optional): The fallback priority. Currently fixed to 1. Other values are processed as 1.
	//
	//   - `targetSmsType` (String, required): The target fallback type. Currently, only `SMS` (text message) is supported.
	//
	//   - `targetTemplateCode` (String, required): The code of the text message template used for fallback.
	//
	//   - `templateVariables` (Object, optional): The key-value pairs of the fallback template variables. The key names must match the variable names in the template. The system passes them through with the original key names.
	//
	//   - `extraParams` (Object, optional): The extended parameters. For example, provide the signature name through `signName`.
	//
	// example:
	//
	// {
	//
	//   "fallbackTimeThreshold": {
	//
	//     "type": "RELATIVE",
	//
	//     "value": 120
	//
	//   },
	//
	//   "fallbackPolicies": [
	//
	//     {
	//
	//       "priority": 1,
	//
	//       "targetSmsType": "SMS",
	//
	//       "targetTemplateCode": "SMS_123456",
	//
	//       "templateVariables": {
	//
	//         "code": "1234"
	//
	//       }
	//
	//     }
	//
	//   ]
	//
	// }
	FallbackStrategy *string `json:"FallbackStrategy,omitempty" xml:"FallbackStrategy,omitempty"`
	// The external transaction extension field, which is carried in the receipt message.
	//
	// example:
	//
	// 12391244932857
	OutId *string `json:"OutId,omitempty" xml:"OutId,omitempty"`
	// The 11-digit mobile phone number.
	//
	// This parameter is required.
	//
	// example:
	//
	// 13500001234
	PhoneNumbers *string `json:"PhoneNumbers,omitempty" xml:"PhoneNumbers,omitempty"`
	// The name of the SMS signature.
	//
	// This parameter is required.
	//
	// example:
	//
	// Alibaba Cloud 5G Message
	SignName *string `json:"SignName,omitempty" xml:"SignName,omitempty"`
	// The template code.
	//
	// This parameter is required.
	//
	// example:
	//
	// RCS_SMS_10001052
	TemplateCode *string `json:"TemplateCode,omitempty" xml:"TemplateCode,omitempty"`
	// The template parameters in JSON format, such as {"username":"Li","account":"1001112"}.
	//
	// example:
	//
	// {"username":"Li","account":"1001112"}
	TemplateParam *string `json:"TemplateParam,omitempty" xml:"TemplateParam,omitempty"`
}

func (s SendRCSRequest) String() string {
	return dara.Prettify(s)
}

func (s SendRCSRequest) GoString() string {
	return s.String()
}

func (s *SendRCSRequest) GetFallbackStrategy() *string {
	return s.FallbackStrategy
}

func (s *SendRCSRequest) GetOutId() *string {
	return s.OutId
}

func (s *SendRCSRequest) GetPhoneNumbers() *string {
	return s.PhoneNumbers
}

func (s *SendRCSRequest) GetSignName() *string {
	return s.SignName
}

func (s *SendRCSRequest) GetTemplateCode() *string {
	return s.TemplateCode
}

func (s *SendRCSRequest) GetTemplateParam() *string {
	return s.TemplateParam
}

func (s *SendRCSRequest) SetFallbackStrategy(v string) *SendRCSRequest {
	s.FallbackStrategy = &v
	return s
}

func (s *SendRCSRequest) SetOutId(v string) *SendRCSRequest {
	s.OutId = &v
	return s
}

func (s *SendRCSRequest) SetPhoneNumbers(v string) *SendRCSRequest {
	s.PhoneNumbers = &v
	return s
}

func (s *SendRCSRequest) SetSignName(v string) *SendRCSRequest {
	s.SignName = &v
	return s
}

func (s *SendRCSRequest) SetTemplateCode(v string) *SendRCSRequest {
	s.TemplateCode = &v
	return s
}

func (s *SendRCSRequest) SetTemplateParam(v string) *SendRCSRequest {
	s.TemplateParam = &v
	return s
}

func (s *SendRCSRequest) Validate() error {
	return dara.Validate(s)
}
