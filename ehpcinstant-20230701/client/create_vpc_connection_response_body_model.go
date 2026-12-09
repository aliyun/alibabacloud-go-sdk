// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateVpcConnectionResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *CreateVpcConnectionResponseBody
	GetRequestId() *string
	SetVpcConnectionId(v string) *CreateVpcConnectionResponseBody
	GetVpcConnectionId() *string
}

type CreateVpcConnectionResponseBody struct {
	// Id of the request
	//
	// example:
	//
	// 896D338C-E4F4-41EC-A154-D605E5DE****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The ID of the network connectivity.
	//
	// example:
	//
	// vc-xxx
	VpcConnectionId *string `json:"VpcConnectionId,omitempty" xml:"VpcConnectionId,omitempty"`
}

func (s CreateVpcConnectionResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CreateVpcConnectionResponseBody) GoString() string {
	return s.String()
}

func (s *CreateVpcConnectionResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CreateVpcConnectionResponseBody) GetVpcConnectionId() *string {
	return s.VpcConnectionId
}

func (s *CreateVpcConnectionResponseBody) SetRequestId(v string) *CreateVpcConnectionResponseBody {
	s.RequestId = &v
	return s
}

func (s *CreateVpcConnectionResponseBody) SetVpcConnectionId(v string) *CreateVpcConnectionResponseBody {
	s.VpcConnectionId = &v
	return s
}

func (s *CreateVpcConnectionResponseBody) Validate() error {
	return dara.Validate(s)
}
