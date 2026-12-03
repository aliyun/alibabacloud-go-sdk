// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iVerifySmsCodeRequest interface {
	dara.Model
	String() string
	GoString() string
	SetPhoneNumber(v string) *VerifySmsCodeRequest
	GetPhoneNumber() *string
	SetSmsCode(v string) *VerifySmsCodeRequest
	GetSmsCode() *string
	SetSmsToken(v string) *VerifySmsCodeRequest
	GetSmsToken() *string
}

type VerifySmsCodeRequest struct {
	// The mobile phone number. This parameter is returned when the SMS verification code is obtained.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1321111****
	PhoneNumber *string `json:"PhoneNumber,omitempty" xml:"PhoneNumber,omitempty"`
	// The verification code.
	//
	// This parameter is required.
	//
	// example:
	//
	// 12****
	SmsCode *string `json:"SmsCode,omitempty" xml:"SmsCode,omitempty"`
	// The SMS token.
	//
	// When you successfully call the operation for sending verification codes in the SMS verification code SDK, the end user receives an SMS verification code, and the SDK returns an SmsToken for SMS verification code validation. For Android clients, call the sendVerifyCode operation to send the verification code. For iOS clients, call the sendVerifyCodeWithTimeout operation to send the verification code. For more information, see [Integration overview](https://help.aliyun.com/document_detail/400434.html).
	//
	// This parameter is required.
	//
	// example:
	//
	// sddsbvdbvjd****
	SmsToken *string `json:"SmsToken,omitempty" xml:"SmsToken,omitempty"`
}

func (s VerifySmsCodeRequest) String() string {
	return dara.Prettify(s)
}

func (s VerifySmsCodeRequest) GoString() string {
	return s.String()
}

func (s *VerifySmsCodeRequest) GetPhoneNumber() *string {
	return s.PhoneNumber
}

func (s *VerifySmsCodeRequest) GetSmsCode() *string {
	return s.SmsCode
}

func (s *VerifySmsCodeRequest) GetSmsToken() *string {
	return s.SmsToken
}

func (s *VerifySmsCodeRequest) SetPhoneNumber(v string) *VerifySmsCodeRequest {
	s.PhoneNumber = &v
	return s
}

func (s *VerifySmsCodeRequest) SetSmsCode(v string) *VerifySmsCodeRequest {
	s.SmsCode = &v
	return s
}

func (s *VerifySmsCodeRequest) SetSmsToken(v string) *VerifySmsCodeRequest {
	s.SmsToken = &v
	return s
}

func (s *VerifySmsCodeRequest) Validate() error {
	return dara.Validate(s)
}
