// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSetManagerUserResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *SetManagerUserResponseBody
	GetRequestId() *string
}

type SetManagerUserResponseBody struct {
	// The unique ID of the request.
	//
	// example:
	//
	// 1CBAFFAB-B697-4049-A9B1-67E1FC5F****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s SetManagerUserResponseBody) String() string {
	return dara.Prettify(s)
}

func (s SetManagerUserResponseBody) GoString() string {
	return s.String()
}

func (s *SetManagerUserResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *SetManagerUserResponseBody) SetRequestId(v string) *SetManagerUserResponseBody {
	s.RequestId = &v
	return s
}

func (s *SetManagerUserResponseBody) Validate() error {
	return dara.Validate(s)
}
