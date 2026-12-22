// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyProtectionModuleStatusResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *ModifyProtectionModuleStatusResponseBody
	GetRequestId() *string
}

type ModifyProtectionModuleStatusResponseBody struct {
	// The ID of the request.
	//
	// example:
	//
	// D7861F61-5B61-46CE-A47C-6B19160D5EB0
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s ModifyProtectionModuleStatusResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ModifyProtectionModuleStatusResponseBody) GoString() string {
	return s.String()
}

func (s *ModifyProtectionModuleStatusResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ModifyProtectionModuleStatusResponseBody) SetRequestId(v string) *ModifyProtectionModuleStatusResponseBody {
	s.RequestId = &v
	return s
}

func (s *ModifyProtectionModuleStatusResponseBody) Validate() error {
	return dara.Validate(s)
}
