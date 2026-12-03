// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyUserLoginPolicyOrderResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *ModifyUserLoginPolicyOrderResponseBody
	GetRequestId() *string
}

type ModifyUserLoginPolicyOrderResponseBody struct {
	// The unique ID of the request.
	//
	// example:
	//
	// 1CBAFFAB-B697-4049-A9B1-67E1FC5F****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s ModifyUserLoginPolicyOrderResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ModifyUserLoginPolicyOrderResponseBody) GoString() string {
	return s.String()
}

func (s *ModifyUserLoginPolicyOrderResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ModifyUserLoginPolicyOrderResponseBody) SetRequestId(v string) *ModifyUserLoginPolicyOrderResponseBody {
	s.RequestId = &v
	return s
}

func (s *ModifyUserLoginPolicyOrderResponseBody) Validate() error {
	return dara.Validate(s)
}
