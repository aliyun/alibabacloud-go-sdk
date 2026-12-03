// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUnbindCustomDomainRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCustomDomain(v string) *UnbindCustomDomainRequest
	GetCustomDomain() *string
	SetMainBizType(v string) *UnbindCustomDomainRequest
	GetMainBizType() *string
}

type UnbindCustomDomainRequest struct {
	// The custom domain name to be dissociated.
	//
	// example:
	//
	// desktop.example.com
	CustomDomain *string `json:"CustomDomain,omitempty" xml:"CustomDomain,omitempty"`
	// The business type that corresponds to the custom domain name configuration.
	//
	// example:
	//
	// enterprise
	MainBizType *string `json:"MainBizType,omitempty" xml:"MainBizType,omitempty"`
}

func (s UnbindCustomDomainRequest) String() string {
	return dara.Prettify(s)
}

func (s UnbindCustomDomainRequest) GoString() string {
	return s.String()
}

func (s *UnbindCustomDomainRequest) GetCustomDomain() *string {
	return s.CustomDomain
}

func (s *UnbindCustomDomainRequest) GetMainBizType() *string {
	return s.MainBizType
}

func (s *UnbindCustomDomainRequest) SetCustomDomain(v string) *UnbindCustomDomainRequest {
	s.CustomDomain = &v
	return s
}

func (s *UnbindCustomDomainRequest) SetMainBizType(v string) *UnbindCustomDomainRequest {
	s.MainBizType = &v
	return s
}

func (s *UnbindCustomDomainRequest) Validate() error {
	return dara.Validate(s)
}
