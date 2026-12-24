// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSendItsmVerifyCodeRequest interface {
	dara.Model
	String() string
	GoString() string
	SetContactId(v string) *SendItsmVerifyCodeRequest
	GetContactId() *string
	SetPhone(v string) *SendItsmVerifyCodeRequest
	GetPhone() *string
	SetPhoneCode(v string) *SendItsmVerifyCodeRequest
	GetPhoneCode() *string
	SetSession(v string) *SendItsmVerifyCodeRequest
	GetSession() *string
	SetWorkspace(v string) *SendItsmVerifyCodeRequest
	GetWorkspace() *string
}

type SendItsmVerifyCodeRequest struct {
	// The ID of the contact who receives the verification code. When the verification code is sent by this ID, it is sent to the mobile phone number registered for the contact.
	//
	// example:
	//
	// 72f1c6e4-2b35-4d90-8fa1-eca70b439d26
	ContactId *string `json:"contactId,omitempty" xml:"contactId,omitempty"`
	// The mobile phone number used to receive the verification code in the H5 process. The number must match the registered and verified number of the contact. You can specify the country or region code by using `phoneCode`.
	//
	// example:
	//
	// 138****0000
	Phone *string `json:"phone,omitempty" xml:"phone,omitempty"`
	// The country code of the phone number, such as 86, 852, or 65. If this parameter is not specified or is set to 86, the number is considered a number in the Chinese mainland. If the value is not 86, the downstream service concatenates the number in the 00<country code><phone number> format.
	//
	// example:
	//
	// 86
	PhoneCode *string `json:"phoneCode,omitempty" xml:"phoneCode,omitempty"`
	// The H5 session token for ITSM. When sending a verification code by mobile phone number through an H5 session, pass this parameter together with `phone`.
	//
	// example:
	//
	// [REDACTED JWT]
	Session *string `json:"session,omitempty" xml:"session,omitempty"`
	// The name of the CloudMonitor workspace used when sending the verification code by contact ID. The H5 process uses the workspace in the session.
	//
	// example:
	//
	// default-cms-1234567890123456-cn-hangzhou
	Workspace *string `json:"workspace,omitempty" xml:"workspace,omitempty"`
}

func (s SendItsmVerifyCodeRequest) String() string {
	return dara.Prettify(s)
}

func (s SendItsmVerifyCodeRequest) GoString() string {
	return s.String()
}

func (s *SendItsmVerifyCodeRequest) GetContactId() *string {
	return s.ContactId
}

func (s *SendItsmVerifyCodeRequest) GetPhone() *string {
	return s.Phone
}

func (s *SendItsmVerifyCodeRequest) GetPhoneCode() *string {
	return s.PhoneCode
}

func (s *SendItsmVerifyCodeRequest) GetSession() *string {
	return s.Session
}

func (s *SendItsmVerifyCodeRequest) GetWorkspace() *string {
	return s.Workspace
}

func (s *SendItsmVerifyCodeRequest) SetContactId(v string) *SendItsmVerifyCodeRequest {
	s.ContactId = &v
	return s
}

func (s *SendItsmVerifyCodeRequest) SetPhone(v string) *SendItsmVerifyCodeRequest {
	s.Phone = &v
	return s
}

func (s *SendItsmVerifyCodeRequest) SetPhoneCode(v string) *SendItsmVerifyCodeRequest {
	s.PhoneCode = &v
	return s
}

func (s *SendItsmVerifyCodeRequest) SetSession(v string) *SendItsmVerifyCodeRequest {
	s.Session = &v
	return s
}

func (s *SendItsmVerifyCodeRequest) SetWorkspace(v string) *SendItsmVerifyCodeRequest {
	s.Workspace = &v
	return s
}

func (s *SendItsmVerifyCodeRequest) Validate() error {
	return dara.Validate(s)
}
