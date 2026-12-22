// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSetDomainRuleGroupResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *SetDomainRuleGroupResponseBody
	GetRequestId() *string
}

type SetDomainRuleGroupResponseBody struct {
	// The ID of the request.
	//
	// example:
	//
	// D7861F61-5B61-46CE-A47C-6B19****5EB0
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s SetDomainRuleGroupResponseBody) String() string {
	return dara.Prettify(s)
}

func (s SetDomainRuleGroupResponseBody) GoString() string {
	return s.String()
}

func (s *SetDomainRuleGroupResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *SetDomainRuleGroupResponseBody) SetRequestId(v string) *SetDomainRuleGroupResponseBody {
	s.RequestId = &v
	return s
}

func (s *SetDomainRuleGroupResponseBody) Validate() error {
	return dara.Validate(s)
}
