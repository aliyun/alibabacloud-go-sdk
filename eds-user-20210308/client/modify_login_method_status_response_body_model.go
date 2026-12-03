// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyLoginMethodStatusResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *ModifyLoginMethodStatusResponseBody
	GetRequestId() *string
}

type ModifyLoginMethodStatusResponseBody struct {
	// The unique ID of the request.
	//
	// example:
	//
	// 1CBAFFAB-B697-4049-A9B1-67E1FC5F****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s ModifyLoginMethodStatusResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ModifyLoginMethodStatusResponseBody) GoString() string {
	return s.String()
}

func (s *ModifyLoginMethodStatusResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ModifyLoginMethodStatusResponseBody) SetRequestId(v string) *ModifyLoginMethodStatusResponseBody {
	s.RequestId = &v
	return s
}

func (s *ModifyLoginMethodStatusResponseBody) Validate() error {
	return dara.Validate(s)
}
