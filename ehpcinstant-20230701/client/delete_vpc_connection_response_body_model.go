// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteVpcConnectionResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *DeleteVpcConnectionResponseBody
	GetRequestId() *string
}

type DeleteVpcConnectionResponseBody struct {
	// Id of the request
	//
	// example:
	//
	// 04F0F334-1335-436C-A1D7-6C044FE7****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s DeleteVpcConnectionResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DeleteVpcConnectionResponseBody) GoString() string {
	return s.String()
}

func (s *DeleteVpcConnectionResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DeleteVpcConnectionResponseBody) SetRequestId(v string) *DeleteVpcConnectionResponseBody {
	s.RequestId = &v
	return s
}

func (s *DeleteVpcConnectionResponseBody) Validate() error {
	return dara.Validate(s)
}
