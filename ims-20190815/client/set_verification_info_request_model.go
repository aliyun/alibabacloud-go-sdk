// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSetVerificationInfoRequest interface {
	dara.Model
	String() string
	GoString() string
	SetEmail(v string) *SetVerificationInfoRequest
	GetEmail() *string
	SetMobilePhone(v string) *SetVerificationInfoRequest
	GetMobilePhone() *string
	SetUserPrincipalName(v string) *SetVerificationInfoRequest
	GetUserPrincipalName() *string
	SetVerifyType(v string) *SetVerificationInfoRequest
	GetVerifyType() *string
}

type SetVerificationInfoRequest struct {
	// The email address.
	//
	// > This parameter is required when `VerifyType` is set to `email`.
	//
	// example:
	//
	// username@example.com
	Email *string `json:"Email,omitempty" xml:"Email,omitempty"`
	// The mobile phone number.
	//
	// > This parameter is required when `VerifyType` is set to `sms`.
	//
	// example:
	//
	// 86-13900001234
	MobilePhone *string `json:"MobilePhone,omitempty" xml:"MobilePhone,omitempty"`
	// The logon name of the Resource Access Management (RAM) user.
	//
	// example:
	//
	// test@example.onaliyun.com
	UserPrincipalName *string `json:"UserPrincipalName,omitempty" xml:"UserPrincipalName,omitempty"`
	// The multi-factor authentication method. Valid values:
	//
	// - sms: secure phone
	//
	// - email: security email address
	//
	// example:
	//
	// sms
	VerifyType *string `json:"VerifyType,omitempty" xml:"VerifyType,omitempty"`
}

func (s SetVerificationInfoRequest) String() string {
	return dara.Prettify(s)
}

func (s SetVerificationInfoRequest) GoString() string {
	return s.String()
}

func (s *SetVerificationInfoRequest) GetEmail() *string {
	return s.Email
}

func (s *SetVerificationInfoRequest) GetMobilePhone() *string {
	return s.MobilePhone
}

func (s *SetVerificationInfoRequest) GetUserPrincipalName() *string {
	return s.UserPrincipalName
}

func (s *SetVerificationInfoRequest) GetVerifyType() *string {
	return s.VerifyType
}

func (s *SetVerificationInfoRequest) SetEmail(v string) *SetVerificationInfoRequest {
	s.Email = &v
	return s
}

func (s *SetVerificationInfoRequest) SetMobilePhone(v string) *SetVerificationInfoRequest {
	s.MobilePhone = &v
	return s
}

func (s *SetVerificationInfoRequest) SetUserPrincipalName(v string) *SetVerificationInfoRequest {
	s.UserPrincipalName = &v
	return s
}

func (s *SetVerificationInfoRequest) SetVerifyType(v string) *SetVerificationInfoRequest {
	s.VerifyType = &v
	return s
}

func (s *SetVerificationInfoRequest) Validate() error {
	return dara.Validate(s)
}
