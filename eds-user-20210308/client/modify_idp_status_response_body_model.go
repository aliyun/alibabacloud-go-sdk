// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyIdpStatusResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *ModifyIdpStatusResponseBody
	GetRequestId() *string
}

type ModifyIdpStatusResponseBody struct {
	// The unique ID of the request.
	//
	// example:
	//
	// 1CBAFFAB-B697-4049-A9B1-67E1FC5F****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s ModifyIdpStatusResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ModifyIdpStatusResponseBody) GoString() string {
	return s.String()
}

func (s *ModifyIdpStatusResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ModifyIdpStatusResponseBody) SetRequestId(v string) *ModifyIdpStatusResponseBody {
	s.RequestId = &v
	return s
}

func (s *ModifyIdpStatusResponseBody) Validate() error {
	return dara.Validate(s)
}
