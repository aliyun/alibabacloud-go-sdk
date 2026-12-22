// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyProtectionRuleCacheStatusResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *ModifyProtectionRuleCacheStatusResponseBody
	GetRequestId() *string
}

type ModifyProtectionRuleCacheStatusResponseBody struct {
	// The request ID.
	//
	// example:
	//
	// D7861F61-5B61-46CE-A47C-6B19160D5EB0
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s ModifyProtectionRuleCacheStatusResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ModifyProtectionRuleCacheStatusResponseBody) GoString() string {
	return s.String()
}

func (s *ModifyProtectionRuleCacheStatusResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ModifyProtectionRuleCacheStatusResponseBody) SetRequestId(v string) *ModifyProtectionRuleCacheStatusResponseBody {
	s.RequestId = &v
	return s
}

func (s *ModifyProtectionRuleCacheStatusResponseBody) Validate() error {
	return dara.Validate(s)
}
