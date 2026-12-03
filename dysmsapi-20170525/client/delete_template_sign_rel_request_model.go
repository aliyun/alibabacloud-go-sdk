// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteTemplateSignRelRequest interface {
	dara.Model
	String() string
	GoString() string
	SetSignNames(v string) *DeleteTemplateSignRelRequest
	GetSignNames() *string
	SetTemplateCode(v string) *DeleteTemplateSignRelRequest
	GetTemplateCode() *string
}

type DeleteTemplateSignRelRequest struct {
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

func (s DeleteTemplateSignRelRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteTemplateSignRelRequest) GoString() string {
	return s.String()
}

func (s *DeleteTemplateSignRelRequest) GetSignNames() *string {
	return s.SignNames
}

func (s *DeleteTemplateSignRelRequest) GetTemplateCode() *string {
	return s.TemplateCode
}

func (s *DeleteTemplateSignRelRequest) SetSignNames(v string) *DeleteTemplateSignRelRequest {
	s.SignNames = &v
	return s
}

func (s *DeleteTemplateSignRelRequest) SetTemplateCode(v string) *DeleteTemplateSignRelRequest {
	s.TemplateCode = &v
	return s
}

func (s *DeleteTemplateSignRelRequest) Validate() error {
	return dara.Validate(s)
}
