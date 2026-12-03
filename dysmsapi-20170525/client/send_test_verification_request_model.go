// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSendTestVerificationRequest interface {
	dara.Model
	String() string
	GoString() string
	SetPhone(v string) *SendTestVerificationRequest
	GetPhone() *string
}

type SendTestVerificationRequest struct {
	// The phone number to receive the SMS message.
	//
	// example:
	//
	// 1390000****
	Phone *string `json:"Phone,omitempty" xml:"Phone,omitempty"`
}

func (s SendTestVerificationRequest) String() string {
	return dara.Prettify(s)
}

func (s SendTestVerificationRequest) GoString() string {
	return s.String()
}

func (s *SendTestVerificationRequest) GetPhone() *string {
	return s.Phone
}

func (s *SendTestVerificationRequest) SetPhone(v string) *SendTestVerificationRequest {
	s.Phone = &v
	return s
}

func (s *SendTestVerificationRequest) Validate() error {
	return dara.Validate(s)
}
