// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateRCSMobileCapableTaskRequest interface {
	dara.Model
	String() string
	GoString() string
	SetPhoneNumbersFile(v string) *CreateRCSMobileCapableTaskRequest
	GetPhoneNumbersFile() *string
	SetSignName(v string) *CreateRCSMobileCapableTaskRequest
	GetSignName() *string
	SetTemplateCode(v string) *CreateRCSMobileCapableTaskRequest
	GetTemplateCode() *string
}

type CreateRCSMobileCapableTaskRequest struct {
	// The TXT file containing the mobile phone numbers to be queried. You must commit the TXT file by using Base64 encoding. Only 11-digit mobile phone numbers without area codes are supported. The file must not contain a header, and each line must contain only one mobile phone number. A single file can contain up to 100,000 mobile phone numbers.
	//
	// This parameter is required.
	//
	// example:
	//
	// MTg4********************DIKMTg4NjgxMDAwMDM=
	PhoneNumbersFile *string `json:"PhoneNumbersFile,omitempty" xml:"PhoneNumbersFile,omitempty"`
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
	// RCS_SMS_100***52
	TemplateCode *string `json:"TemplateCode,omitempty" xml:"TemplateCode,omitempty"`
}

func (s CreateRCSMobileCapableTaskRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateRCSMobileCapableTaskRequest) GoString() string {
	return s.String()
}

func (s *CreateRCSMobileCapableTaskRequest) GetPhoneNumbersFile() *string {
	return s.PhoneNumbersFile
}

func (s *CreateRCSMobileCapableTaskRequest) GetSignName() *string {
	return s.SignName
}

func (s *CreateRCSMobileCapableTaskRequest) GetTemplateCode() *string {
	return s.TemplateCode
}

func (s *CreateRCSMobileCapableTaskRequest) SetPhoneNumbersFile(v string) *CreateRCSMobileCapableTaskRequest {
	s.PhoneNumbersFile = &v
	return s
}

func (s *CreateRCSMobileCapableTaskRequest) SetSignName(v string) *CreateRCSMobileCapableTaskRequest {
	s.SignName = &v
	return s
}

func (s *CreateRCSMobileCapableTaskRequest) SetTemplateCode(v string) *CreateRCSMobileCapableTaskRequest {
	s.TemplateCode = &v
	return s
}

func (s *CreateRCSMobileCapableTaskRequest) Validate() error {
	return dara.Validate(s)
}
