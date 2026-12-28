// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iVerifyItsmOperatorRequest interface {
	dara.Model
	String() string
	GoString() string
	SetContactId(v string) *VerifyItsmOperatorRequest
	GetContactId() *string
	SetPhone(v string) *VerifyItsmOperatorRequest
	GetPhone() *string
	SetPhoneCode(v string) *VerifyItsmOperatorRequest
	GetPhoneCode() *string
	SetSession(v string) *VerifyItsmOperatorRequest
	GetSession() *string
	SetWorkspace(v string) *VerifyItsmOperatorRequest
	GetWorkspace() *string
}

type VerifyItsmOperatorRequest struct {
	// The ID of the contact in the CloudMonitor Event Center, which is used to look up the mobile phone number that receives the verification code based on the contact.
	//
	// example:
	//
	// 11111111-2222-4333-8444-555555555555
	ContactId *string `json:"contactId,omitempty" xml:"contactId,omitempty"`
	// The mobile phone number used for H5 verification. The number must be the same as the registered and verified mobile phone number of the contact. The country or region code is specified by `phoneCode`.
	//
	// example:
	//
	// 138****0000
	Phone *string `json:"phone,omitempty" xml:"phone,omitempty"`
	// The country code of the phone number, such as 86, 852, or 65. If this parameter is not specified or is set to 86, the number is considered a phone number in the Chinese mainland. If the value is not 86, the downstream service concatenates the number in the 00<country code><phone number> format.
	//
	// example:
	//
	// 86
	PhoneCode *string `json:"phoneCode,omitempty" xml:"phoneCode,omitempty"`
	// The H5 session credential in the event notification. This parameter must be passed together with `phone` when verification is performed by using a mobile phone number.
	//
	// example:
	//
	// [REDACTED JWT]
	Session *string `json:"session,omitempty" xml:"session,omitempty"`
	// The workspace identifier of the CloudMonitor Event Center.
	//
	// example:
	//
	// default-cms-1234567890123456-cn-hangzhou
	Workspace *string `json:"workspace,omitempty" xml:"workspace,omitempty"`
}

func (s VerifyItsmOperatorRequest) String() string {
	return dara.Prettify(s)
}

func (s VerifyItsmOperatorRequest) GoString() string {
	return s.String()
}

func (s *VerifyItsmOperatorRequest) GetContactId() *string {
	return s.ContactId
}

func (s *VerifyItsmOperatorRequest) GetPhone() *string {
	return s.Phone
}

func (s *VerifyItsmOperatorRequest) GetPhoneCode() *string {
	return s.PhoneCode
}

func (s *VerifyItsmOperatorRequest) GetSession() *string {
	return s.Session
}

func (s *VerifyItsmOperatorRequest) GetWorkspace() *string {
	return s.Workspace
}

func (s *VerifyItsmOperatorRequest) SetContactId(v string) *VerifyItsmOperatorRequest {
	s.ContactId = &v
	return s
}

func (s *VerifyItsmOperatorRequest) SetPhone(v string) *VerifyItsmOperatorRequest {
	s.Phone = &v
	return s
}

func (s *VerifyItsmOperatorRequest) SetPhoneCode(v string) *VerifyItsmOperatorRequest {
	s.PhoneCode = &v
	return s
}

func (s *VerifyItsmOperatorRequest) SetSession(v string) *VerifyItsmOperatorRequest {
	s.Session = &v
	return s
}

func (s *VerifyItsmOperatorRequest) SetWorkspace(v string) *VerifyItsmOperatorRequest {
	s.Workspace = &v
	return s
}

func (s *VerifyItsmOperatorRequest) Validate() error {
	return dara.Validate(s)
}
