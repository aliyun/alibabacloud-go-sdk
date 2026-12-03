// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iQueryRCSMobileCapableRequest interface {
	dara.Model
	String() string
	GoString() string
	SetPhoneNumbers(v string) *QueryRCSMobileCapableRequest
	GetPhoneNumbers() *string
	SetSignName(v string) *QueryRCSMobileCapableRequest
	GetSignName() *string
	SetTemplateCode(v string) *QueryRCSMobileCapableRequest
	GetTemplateCode() *string
}

type QueryRCSMobileCapableRequest struct {
	// The list of mobile phone numbers to query. Only 11-digit mobile phone numbers without country codes are supported. Separate multiple mobile phone numbers with commas (,). You can specify up to 100 mobile phone numbers.
	//
	// This parameter is required.
	//
	// example:
	//
	// 18868100001,18868100002,18868100003
	PhoneNumbers *string `json:"PhoneNumbers,omitempty" xml:"PhoneNumbers,omitempty"`
	// The name of the text message signature.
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
}

func (s QueryRCSMobileCapableRequest) String() string {
	return dara.Prettify(s)
}

func (s QueryRCSMobileCapableRequest) GoString() string {
	return s.String()
}

func (s *QueryRCSMobileCapableRequest) GetPhoneNumbers() *string {
	return s.PhoneNumbers
}

func (s *QueryRCSMobileCapableRequest) GetSignName() *string {
	return s.SignName
}

func (s *QueryRCSMobileCapableRequest) GetTemplateCode() *string {
	return s.TemplateCode
}

func (s *QueryRCSMobileCapableRequest) SetPhoneNumbers(v string) *QueryRCSMobileCapableRequest {
	s.PhoneNumbers = &v
	return s
}

func (s *QueryRCSMobileCapableRequest) SetSignName(v string) *QueryRCSMobileCapableRequest {
	s.SignName = &v
	return s
}

func (s *QueryRCSMobileCapableRequest) SetTemplateCode(v string) *QueryRCSMobileCapableRequest {
	s.TemplateCode = &v
	return s
}

func (s *QueryRCSMobileCapableRequest) Validate() error {
	return dara.Validate(s)
}
