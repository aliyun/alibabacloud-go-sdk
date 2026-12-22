// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyDomainIpv6StatusResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *ModifyDomainIpv6StatusResponseBody
	GetRequestId() *string
}

type ModifyDomainIpv6StatusResponseBody struct {
	// The ID of the request.
	//
	// example:
	//
	// D7861F61-5B61-46CE-A47C-6B19****5EB0
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s ModifyDomainIpv6StatusResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ModifyDomainIpv6StatusResponseBody) GoString() string {
	return s.String()
}

func (s *ModifyDomainIpv6StatusResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ModifyDomainIpv6StatusResponseBody) SetRequestId(v string) *ModifyDomainIpv6StatusResponseBody {
	s.RequestId = &v
	return s
}

func (s *ModifyDomainIpv6StatusResponseBody) Validate() error {
	return dara.Validate(s)
}
