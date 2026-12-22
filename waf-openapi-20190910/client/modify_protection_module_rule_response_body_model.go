// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyProtectionModuleRuleResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *ModifyProtectionModuleRuleResponseBody
	GetRequestId() *string
}

type ModifyProtectionModuleRuleResponseBody struct {
	// The ID of the request.
	//
	// example:
	//
	// D7861F61-5B61-46CE-A47C-6B19****5EB0
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s ModifyProtectionModuleRuleResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ModifyProtectionModuleRuleResponseBody) GoString() string {
	return s.String()
}

func (s *ModifyProtectionModuleRuleResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ModifyProtectionModuleRuleResponseBody) SetRequestId(v string) *ModifyProtectionModuleRuleResponseBody {
	s.RequestId = &v
	return s
}

func (s *ModifyProtectionModuleRuleResponseBody) Validate() error {
	return dara.Validate(s)
}
