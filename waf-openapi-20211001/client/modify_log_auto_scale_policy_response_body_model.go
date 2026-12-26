// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyLogAutoScalePolicyResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *ModifyLogAutoScalePolicyResponseBody
	GetRequestId() *string
}

type ModifyLogAutoScalePolicyResponseBody struct {
	// The ID of the request.
	//
	// example:
	//
	// D7861F61-5B61-46CE-A47C-6B19****5EB0
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s ModifyLogAutoScalePolicyResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ModifyLogAutoScalePolicyResponseBody) GoString() string {
	return s.String()
}

func (s *ModifyLogAutoScalePolicyResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ModifyLogAutoScalePolicyResponseBody) SetRequestId(v string) *ModifyLogAutoScalePolicyResponseBody {
	s.RequestId = &v
	return s
}

func (s *ModifyLogAutoScalePolicyResponseBody) Validate() error {
	return dara.Validate(s)
}
