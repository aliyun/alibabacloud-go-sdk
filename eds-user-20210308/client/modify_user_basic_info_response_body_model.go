// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyUserBasicInfoResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *ModifyUserBasicInfoResponseBody
	GetRequestId() *string
}

type ModifyUserBasicInfoResponseBody struct {
	// The unique ID of the request.
	//
	// example:
	//
	// 1CBAFFAB-B697-4049-A9B1-67E1FC5F****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s ModifyUserBasicInfoResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ModifyUserBasicInfoResponseBody) GoString() string {
	return s.String()
}

func (s *ModifyUserBasicInfoResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ModifyUserBasicInfoResponseBody) SetRequestId(v string) *ModifyUserBasicInfoResponseBody {
	s.RequestId = &v
	return s
}

func (s *ModifyUserBasicInfoResponseBody) Validate() error {
	return dara.Validate(s)
}
