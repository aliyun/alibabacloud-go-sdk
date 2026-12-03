// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAddTemplateSignRelRequest interface {
	dara.Model
	String() string
	GoString() string
	SetSignNames(v string) *AddTemplateSignRelRequest
	GetSignNames() *string
	SetTemplateCode(v string) *AddTemplateSignRelRequest
	GetTemplateCode() *string
}

type AddTemplateSignRelRequest struct {
	// The signature names. Separate multiple signature names with commas (,).
	//
	// example:
	//
	// Alibaba Cloud
	SignNames *string `json:"SignNames,omitempty" xml:"SignNames,omitempty"`
	// The template code.
	//
	// example:
	//
	// SMS_10000****
	TemplateCode *string `json:"TemplateCode,omitempty" xml:"TemplateCode,omitempty"`
}

func (s AddTemplateSignRelRequest) String() string {
	return dara.Prettify(s)
}

func (s AddTemplateSignRelRequest) GoString() string {
	return s.String()
}

func (s *AddTemplateSignRelRequest) GetSignNames() *string {
	return s.SignNames
}

func (s *AddTemplateSignRelRequest) GetTemplateCode() *string {
	return s.TemplateCode
}

func (s *AddTemplateSignRelRequest) SetSignNames(v string) *AddTemplateSignRelRequest {
	s.SignNames = &v
	return s
}

func (s *AddTemplateSignRelRequest) SetTemplateCode(v string) *AddTemplateSignRelRequest {
	s.TemplateCode = &v
	return s
}

func (s *AddTemplateSignRelRequest) Validate() error {
	return dara.Validate(s)
}
