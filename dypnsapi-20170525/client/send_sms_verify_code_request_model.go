// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSendSmsVerifyCodeRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAutoRetry(v int64) *SendSmsVerifyCodeRequest
	GetAutoRetry() *int64
	SetCodeLength(v int64) *SendSmsVerifyCodeRequest
	GetCodeLength() *int64
	SetCodeType(v int64) *SendSmsVerifyCodeRequest
	GetCodeType() *int64
	SetCountryCode(v string) *SendSmsVerifyCodeRequest
	GetCountryCode() *string
	SetDuplicatePolicy(v int64) *SendSmsVerifyCodeRequest
	GetDuplicatePolicy() *int64
	SetInterval(v int64) *SendSmsVerifyCodeRequest
	GetInterval() *int64
	SetOutId(v string) *SendSmsVerifyCodeRequest
	GetOutId() *string
	SetOwnerId(v int64) *SendSmsVerifyCodeRequest
	GetOwnerId() *int64
	SetPhoneNumber(v string) *SendSmsVerifyCodeRequest
	GetPhoneNumber() *string
	SetResourceOwnerAccount(v string) *SendSmsVerifyCodeRequest
	GetResourceOwnerAccount() *string
	SetResourceOwnerId(v int64) *SendSmsVerifyCodeRequest
	GetResourceOwnerId() *int64
	SetReturnVerifyCode(v bool) *SendSmsVerifyCodeRequest
	GetReturnVerifyCode() *bool
	SetSchemeName(v string) *SendSmsVerifyCodeRequest
	GetSchemeName() *string
	SetSignName(v string) *SendSmsVerifyCodeRequest
	GetSignName() *string
	SetSmsUpExtendCode(v string) *SendSmsVerifyCodeRequest
	GetSmsUpExtendCode() *string
	SetTemplateCode(v string) *SendSmsVerifyCodeRequest
	GetTemplateCode() *string
	SetTemplateParam(v string) *SendSmsVerifyCodeRequest
	GetTemplateParam() *string
	SetValidTime(v int64) *SendSmsVerifyCodeRequest
	GetValidTime() *int64
}

type SendSmsVerifyCodeRequest struct {
	// Specifies whether to automatically replace the signature and retry. This feature is enabled by default. Valid values:
	//
	// - 1: Enable automatic retry. After this feature is enabled, if the carrier returns a clear failure status within the validity period of the verification code, Alibaba Cloud tries to use other methods to send the verification code to improve the delivery success rate. Other methods include but are not limited to retrying through other carriers and replacing the signature.
	//
	// - 0: Disable automatic retry.
	//
	// example:
	//
	// 1
	AutoRetry *int64 `json:"AutoRetry,omitempty" xml:"AutoRetry,omitempty"`
	// The length of the verification code. Valid values: 4 to 8. Default value: 4.
	//
	// example:
	//
	// 4
	CodeLength *int64 `json:"CodeLength,omitempty" xml:"CodeLength,omitempty"`
	// The type of the generated verification code. This parameter is required when a placeholder is passed for the TemplateParam parameter. The system generates the verification code based on the specified rule. Valid values:
	//
	// - 1: Digits only (default).
	//
	// - 2: Uppercase letters only.
	//
	// - 3: Lowercase letters only.
	//
	// - 4: Mixed uppercase and lowercase letters.
	//
	// - 5: Mixed digits and uppercase letters.
	//
	// - 6: Mixed digits and lowercase letters.
	//
	// - 7: Mixed digits, uppercase letters, and lowercase letters.
	//
	// example:
	//
	// 1
	CodeType *int64 `json:"CodeType,omitempty" xml:"CodeType,omitempty"`
	// The country code of the phone number. Default value: 86. Currently, only domestic phone numbers are supported.
	//
	// example:
	//
	// 86
	CountryCode *string `json:"CountryCode,omitempty" xml:"CountryCode,omitempty"`
	// The verification rule that specifies how to handle old verification codes when duplicate verification codes are sent to the same phone number in the same scenario within the validity period. Valid values:
	//
	// - 1: Overwrite (default). The old verification code becomes invalid.
	//
	// - 2: Retain. Multiple verification codes remain valid and can be verified within their validity periods.
	//
	// example:
	//
	// 1
	DuplicatePolicy *int64 `json:"DuplicatePolicy,omitempty" xml:"DuplicatePolicy,omitempty"`
	// The time interval for sending verification codes. Unit: seconds. This parameter is used for frequency control. Default value: 60.
	//
	// example:
	//
	// 60
	Interval *int64 `json:"Interval,omitempty" xml:"Interval,omitempty"`
	// The external serial number.
	//
	// example:
	//
	// External serial number (pass-through)
	OutId   *string `json:"OutId,omitempty" xml:"OutId,omitempty"`
	OwnerId *int64  `json:"OwnerId,omitempty" xml:"OwnerId,omitempty"`
	// The phone number of the SMS recipient.
	//
	// This parameter is required.
	//
	// example:
	//
	// 130****0000
	PhoneNumber          *string `json:"PhoneNumber,omitempty" xml:"PhoneNumber,omitempty"`
	ResourceOwnerAccount *string `json:"ResourceOwnerAccount,omitempty" xml:"ResourceOwnerAccount,omitempty"`
	ResourceOwnerId      *int64  `json:"ResourceOwnerId,omitempty" xml:"ResourceOwnerId,omitempty"`
	// Specifies whether to return the verification code. Valid values:
	//
	// - **true**: Return the verification code.
	//
	// - **false**: Do not return the verification code.
	//
	// example:
	//
	// true
	ReturnVerifyCode *bool `json:"ReturnVerifyCode,omitempty" xml:"ReturnVerifyCode,omitempty"`
	// The scheme name. If you do not specify this parameter, the default value "Default Scheme" is used. The name can be up to 20 characters in length.
	//
	// example:
	//
	// Test scheme
	SchemeName *string `json:"SchemeName,omitempty" xml:"SchemeName,omitempty"`
	// The signature name. Custom signatures are not supported. Use a complimentary signature provided by the system. You can select the signature to be delivered on the [Complimentary Signature Configuration](https://dypns.console.aliyun.com/smsCertParamsConfig/sign) page.
	//
	// This parameter is required.
	//
	// example:
	//
	// Hengchuanglianzhong
	SignName *string `json:"SignName,omitempty" xml:"SignName,omitempty"`
	// The extension code for upstream SMS messages. Upstream SMS messages are sent to communication service providers to customize services, complete queries, or handle business operations. These messages are charged based on the standard SMS rates of carriers.
	//
	// > The extension code is automatically generated by the system when a signature is created and cannot be manually specified. Ignore this field unless you have special requirements. To use this field, contact your account manager.
	//
	// example:
	//
	// 1213123
	SmsUpExtendCode *string `json:"SmsUpExtendCode,omitempty" xml:"SmsUpExtendCode,omitempty"`
	// The SMS template code. If you select a complimentary signature for the `SignName` parameter, you must use a complimentary template to send the SMS. You can select a template that suits your business scenario on the [Complimentary Template Configuration](https://dypns.console.aliyun.com/smsCertParamsConfig/template) page.
	//
	// This parameter is required.
	//
	// example:
	//
	// 100001
	TemplateCode *string `json:"TemplateCode,omitempty" xml:"TemplateCode,omitempty"`
	// The SMS template parameters. You can pass values for the verification code position in two ways:
	//
	// - Use "##code##" as a placeholder and specify the verification code generation rule by using the CodeType parameter.
	//
	// - Pass a specific verification code value to send it directly to the recipient.
	//
	// Example: If the template content is "Your verification code is ${code}. It is valid for ${min} minutes. Do not disclose it to others.".
	//
	// <notice>Replace code in the preceding text with the actual parameter name in your applied verification code template.</notice>
	//
	// - You can pass `{"code":"##code##","min":"5"}` for this field to let the system generate a verification code based on the rule.
	//
	// - Alternatively, you can pass a specific verification code value such as `{"code":"123456","min":"5"}`.
	//
	// > - For `{"code":"##code##","min":"5"}`, the verification code is dynamically generated by the API and can be verified by Alibaba Cloud API operations.
	//
	// > - For `{"code":"123456","min":"5"}`, the verification code is configured by the user and not dynamically generated by the API. Alibaba Cloud API operations cannot verify it.
	//
	// > - If you need to include line breaks in the JSON string, handle them according to the standard JSON protocol.
	//
	// > - For template variable specifications, refer to [SMS template specifications](https://help.aliyun.com/document_detail/108253.html).
	//
	// This parameter is required.
	//
	// example:
	//
	// {"code":"##code##","min":"5"}
	TemplateParam *string `json:"TemplateParam,omitempty" xml:"TemplateParam,omitempty"`
	// The validity period of the verification code. Unit: seconds. Default value: 300.
	//
	// example:
	//
	// 300
	ValidTime *int64 `json:"ValidTime,omitempty" xml:"ValidTime,omitempty"`
}

func (s SendSmsVerifyCodeRequest) String() string {
	return dara.Prettify(s)
}

func (s SendSmsVerifyCodeRequest) GoString() string {
	return s.String()
}

func (s *SendSmsVerifyCodeRequest) GetAutoRetry() *int64 {
	return s.AutoRetry
}

func (s *SendSmsVerifyCodeRequest) GetCodeLength() *int64 {
	return s.CodeLength
}

func (s *SendSmsVerifyCodeRequest) GetCodeType() *int64 {
	return s.CodeType
}

func (s *SendSmsVerifyCodeRequest) GetCountryCode() *string {
	return s.CountryCode
}

func (s *SendSmsVerifyCodeRequest) GetDuplicatePolicy() *int64 {
	return s.DuplicatePolicy
}

func (s *SendSmsVerifyCodeRequest) GetInterval() *int64 {
	return s.Interval
}

func (s *SendSmsVerifyCodeRequest) GetOutId() *string {
	return s.OutId
}

func (s *SendSmsVerifyCodeRequest) GetOwnerId() *int64 {
	return s.OwnerId
}

func (s *SendSmsVerifyCodeRequest) GetPhoneNumber() *string {
	return s.PhoneNumber
}

func (s *SendSmsVerifyCodeRequest) GetResourceOwnerAccount() *string {
	return s.ResourceOwnerAccount
}

func (s *SendSmsVerifyCodeRequest) GetResourceOwnerId() *int64 {
	return s.ResourceOwnerId
}

func (s *SendSmsVerifyCodeRequest) GetReturnVerifyCode() *bool {
	return s.ReturnVerifyCode
}

func (s *SendSmsVerifyCodeRequest) GetSchemeName() *string {
	return s.SchemeName
}

func (s *SendSmsVerifyCodeRequest) GetSignName() *string {
	return s.SignName
}

func (s *SendSmsVerifyCodeRequest) GetSmsUpExtendCode() *string {
	return s.SmsUpExtendCode
}

func (s *SendSmsVerifyCodeRequest) GetTemplateCode() *string {
	return s.TemplateCode
}

func (s *SendSmsVerifyCodeRequest) GetTemplateParam() *string {
	return s.TemplateParam
}

func (s *SendSmsVerifyCodeRequest) GetValidTime() *int64 {
	return s.ValidTime
}

func (s *SendSmsVerifyCodeRequest) SetAutoRetry(v int64) *SendSmsVerifyCodeRequest {
	s.AutoRetry = &v
	return s
}

func (s *SendSmsVerifyCodeRequest) SetCodeLength(v int64) *SendSmsVerifyCodeRequest {
	s.CodeLength = &v
	return s
}

func (s *SendSmsVerifyCodeRequest) SetCodeType(v int64) *SendSmsVerifyCodeRequest {
	s.CodeType = &v
	return s
}

func (s *SendSmsVerifyCodeRequest) SetCountryCode(v string) *SendSmsVerifyCodeRequest {
	s.CountryCode = &v
	return s
}

func (s *SendSmsVerifyCodeRequest) SetDuplicatePolicy(v int64) *SendSmsVerifyCodeRequest {
	s.DuplicatePolicy = &v
	return s
}

func (s *SendSmsVerifyCodeRequest) SetInterval(v int64) *SendSmsVerifyCodeRequest {
	s.Interval = &v
	return s
}

func (s *SendSmsVerifyCodeRequest) SetOutId(v string) *SendSmsVerifyCodeRequest {
	s.OutId = &v
	return s
}

func (s *SendSmsVerifyCodeRequest) SetOwnerId(v int64) *SendSmsVerifyCodeRequest {
	s.OwnerId = &v
	return s
}

func (s *SendSmsVerifyCodeRequest) SetPhoneNumber(v string) *SendSmsVerifyCodeRequest {
	s.PhoneNumber = &v
	return s
}

func (s *SendSmsVerifyCodeRequest) SetResourceOwnerAccount(v string) *SendSmsVerifyCodeRequest {
	s.ResourceOwnerAccount = &v
	return s
}

func (s *SendSmsVerifyCodeRequest) SetResourceOwnerId(v int64) *SendSmsVerifyCodeRequest {
	s.ResourceOwnerId = &v
	return s
}

func (s *SendSmsVerifyCodeRequest) SetReturnVerifyCode(v bool) *SendSmsVerifyCodeRequest {
	s.ReturnVerifyCode = &v
	return s
}

func (s *SendSmsVerifyCodeRequest) SetSchemeName(v string) *SendSmsVerifyCodeRequest {
	s.SchemeName = &v
	return s
}

func (s *SendSmsVerifyCodeRequest) SetSignName(v string) *SendSmsVerifyCodeRequest {
	s.SignName = &v
	return s
}

func (s *SendSmsVerifyCodeRequest) SetSmsUpExtendCode(v string) *SendSmsVerifyCodeRequest {
	s.SmsUpExtendCode = &v
	return s
}

func (s *SendSmsVerifyCodeRequest) SetTemplateCode(v string) *SendSmsVerifyCodeRequest {
	s.TemplateCode = &v
	return s
}

func (s *SendSmsVerifyCodeRequest) SetTemplateParam(v string) *SendSmsVerifyCodeRequest {
	s.TemplateParam = &v
	return s
}

func (s *SendSmsVerifyCodeRequest) SetValidTime(v int64) *SendSmsVerifyCodeRequest {
	s.ValidTime = &v
	return s
}

func (s *SendSmsVerifyCodeRequest) Validate() error {
	return dara.Validate(s)
}
