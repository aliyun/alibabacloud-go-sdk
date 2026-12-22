// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateDomainResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCname(v string) *CreateDomainResponseBody
	GetCname() *string
	SetRequestId(v string) *CreateDomainResponseBody
	GetRequestId() *string
}

type CreateDomainResponseBody struct {
	// The CNAME address assigned by WAF to the domain name.
	//
	// > This parameter is returned only when the domain name is added to WAF in CNAME mode, which means the **AccessType*	- request parameter is set to **waf-cloud-dns**.
	//
	// example:
	//
	// mmspx7qhfvnfzggheh1g2wnbhog66vcv.****.com
	Cname *string `json:"Cname,omitempty" xml:"Cname,omitempty"`
	// The ID of the request.
	//
	// example:
	//
	// D7861F61-5B61-46CE-A47C-6B19****5EB0
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s CreateDomainResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CreateDomainResponseBody) GoString() string {
	return s.String()
}

func (s *CreateDomainResponseBody) GetCname() *string {
	return s.Cname
}

func (s *CreateDomainResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CreateDomainResponseBody) SetCname(v string) *CreateDomainResponseBody {
	s.Cname = &v
	return s
}

func (s *CreateDomainResponseBody) SetRequestId(v string) *CreateDomainResponseBody {
	s.RequestId = &v
	return s
}

func (s *CreateDomainResponseBody) Validate() error {
	return dara.Validate(s)
}
