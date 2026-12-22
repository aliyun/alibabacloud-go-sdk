// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyProtectionRuleStatusResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *ModifyProtectionRuleStatusResponseBody
	GetRequestId() *string
}

type ModifyProtectionRuleStatusResponseBody struct {
	// The request ID.
	//
	// example:
	//
	// D7861F61-5B61-46CE-A47C-6B19****5EB0
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s ModifyProtectionRuleStatusResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ModifyProtectionRuleStatusResponseBody) GoString() string {
	return s.String()
}

func (s *ModifyProtectionRuleStatusResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ModifyProtectionRuleStatusResponseBody) SetRequestId(v string) *ModifyProtectionRuleStatusResponseBody {
	s.RequestId = &v
	return s
}

func (s *ModifyProtectionRuleStatusResponseBody) Validate() error {
	return dara.Validate(s)
}
