// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCheckCustomDomainCnameBindRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCustomDomain(v string) *CheckCustomDomainCnameBindRequest
	GetCustomDomain() *string
	SetMainBizType(v string) *CheckCustomDomainCnameBindRequest
	GetMainBizType() *string
}

type CheckCustomDomainCnameBindRequest struct {
	// The domain name whose binding status is to be checked.
	//
	// example:
	//
	// desktop.example.com
	CustomDomain *string `json:"CustomDomain,omitempty" xml:"CustomDomain,omitempty"`
	// The primary business type.
	//
	// example:
	//
	// enterprise
	MainBizType *string `json:"MainBizType,omitempty" xml:"MainBizType,omitempty"`
}

func (s CheckCustomDomainCnameBindRequest) String() string {
	return dara.Prettify(s)
}

func (s CheckCustomDomainCnameBindRequest) GoString() string {
	return s.String()
}

func (s *CheckCustomDomainCnameBindRequest) GetCustomDomain() *string {
	return s.CustomDomain
}

func (s *CheckCustomDomainCnameBindRequest) GetMainBizType() *string {
	return s.MainBizType
}

func (s *CheckCustomDomainCnameBindRequest) SetCustomDomain(v string) *CheckCustomDomainCnameBindRequest {
	s.CustomDomain = &v
	return s
}

func (s *CheckCustomDomainCnameBindRequest) SetMainBizType(v string) *CheckCustomDomainCnameBindRequest {
	s.MainBizType = &v
	return s
}

func (s *CheckCustomDomainCnameBindRequest) Validate() error {
	return dara.Validate(s)
}
