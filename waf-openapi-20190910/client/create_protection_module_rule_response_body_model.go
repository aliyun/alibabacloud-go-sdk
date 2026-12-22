// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateProtectionModuleRuleResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *CreateProtectionModuleRuleResponseBody
	GetRequestId() *string
}

type CreateProtectionModuleRuleResponseBody struct {
	// The ID of the request.
	//
	// example:
	//
	// D7861F61-5B61-46CE-A47C-6B19****5EB0
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s CreateProtectionModuleRuleResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CreateProtectionModuleRuleResponseBody) GoString() string {
	return s.String()
}

func (s *CreateProtectionModuleRuleResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CreateProtectionModuleRuleResponseBody) SetRequestId(v string) *CreateProtectionModuleRuleResponseBody {
	s.RequestId = &v
	return s
}

func (s *CreateProtectionModuleRuleResponseBody) Validate() error {
	return dara.Validate(s)
}
