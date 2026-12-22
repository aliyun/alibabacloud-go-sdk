// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyLogServiceStatusResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *ModifyLogServiceStatusResponseBody
	GetRequestId() *string
}

type ModifyLogServiceStatusResponseBody struct {
	// The request ID.
	//
	// example:
	//
	// D7861F61-5B61-46CE-A47C-6B19160D5EB0
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s ModifyLogServiceStatusResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ModifyLogServiceStatusResponseBody) GoString() string {
	return s.String()
}

func (s *ModifyLogServiceStatusResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ModifyLogServiceStatusResponseBody) SetRequestId(v string) *ModifyLogServiceStatusResponseBody {
	s.RequestId = &v
	return s
}

func (s *ModifyLogServiceStatusResponseBody) Validate() error {
	return dara.Validate(s)
}
