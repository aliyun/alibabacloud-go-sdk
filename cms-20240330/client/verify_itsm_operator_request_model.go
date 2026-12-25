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
	// example:
	//
	// 11111111-2222-4333-8444-555555555555
	ContactId *string `json:"contactId,omitempty" xml:"contactId,omitempty"`
	// example:
	//
	// 138****0000
	Phone *string `json:"phone,omitempty" xml:"phone,omitempty"`
	// example:
	//
	// 86
	PhoneCode *string `json:"phoneCode,omitempty" xml:"phoneCode,omitempty"`
	// example:
	//
	// [REDACTED JWT]
	Session *string `json:"session,omitempty" xml:"session,omitempty"`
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
