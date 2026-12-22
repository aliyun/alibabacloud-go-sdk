// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyProtectionModuleModeResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *ModifyProtectionModuleModeResponseBody
	GetRequestId() *string
}

type ModifyProtectionModuleModeResponseBody struct {
	// The request ID.
	//
	// example:
	//
	// D7861F61-5B61-46CE-A47C-6B19****5EB0
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s ModifyProtectionModuleModeResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ModifyProtectionModuleModeResponseBody) GoString() string {
	return s.String()
}

func (s *ModifyProtectionModuleModeResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ModifyProtectionModuleModeResponseBody) SetRequestId(v string) *ModifyProtectionModuleModeResponseBody {
	s.RequestId = &v
	return s
}

func (s *ModifyProtectionModuleModeResponseBody) Validate() error {
	return dara.Validate(s)
}
