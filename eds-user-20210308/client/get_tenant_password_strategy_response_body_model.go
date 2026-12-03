// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetTenantPasswordStrategyResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAlternativeChars(v []*string) *GetTenantPasswordStrategyResponseBody
	GetAlternativeChars() []*string
	SetPasswordLength(v string) *GetTenantPasswordStrategyResponseBody
	GetPasswordLength() *string
	SetRequestId(v string) *GetTenantPasswordStrategyResponseBody
	GetRequestId() *string
}

type GetTenantPasswordStrategyResponseBody struct {
	// The list of alternative characters in the password policy.
	AlternativeChars []*string `json:"AlternativeChars,omitempty" xml:"AlternativeChars,omitempty" type:"Repeated"`
	// The password length required by the password policy.
	//
	// example:
	//
	// 10
	PasswordLength *string `json:"PasswordLength,omitempty" xml:"PasswordLength,omitempty"`
	// The unique ID of the request.
	//
	// example:
	//
	// 1CBAFFAB-B697-4049-A9B1-67E1FC5F****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s GetTenantPasswordStrategyResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetTenantPasswordStrategyResponseBody) GoString() string {
	return s.String()
}

func (s *GetTenantPasswordStrategyResponseBody) GetAlternativeChars() []*string {
	return s.AlternativeChars
}

func (s *GetTenantPasswordStrategyResponseBody) GetPasswordLength() *string {
	return s.PasswordLength
}

func (s *GetTenantPasswordStrategyResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetTenantPasswordStrategyResponseBody) SetAlternativeChars(v []*string) *GetTenantPasswordStrategyResponseBody {
	s.AlternativeChars = v
	return s
}

func (s *GetTenantPasswordStrategyResponseBody) SetPasswordLength(v string) *GetTenantPasswordStrategyResponseBody {
	s.PasswordLength = &v
	return s
}

func (s *GetTenantPasswordStrategyResponseBody) SetRequestId(v string) *GetTenantPasswordStrategyResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetTenantPasswordStrategyResponseBody) Validate() error {
	return dara.Validate(s)
}
