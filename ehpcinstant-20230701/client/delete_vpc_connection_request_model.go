// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteVpcConnectionRequest interface {
	dara.Model
	String() string
	GoString() string
	SetVpcConnectionId(v string) *DeleteVpcConnectionRequest
	GetVpcConnectionId() *string
}

type DeleteVpcConnectionRequest struct {
	// The network connectivity ID.
	//
	// example:
	//
	// vc-xxx
	VpcConnectionId *string `json:"VpcConnectionId,omitempty" xml:"VpcConnectionId,omitempty"`
}

func (s DeleteVpcConnectionRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteVpcConnectionRequest) GoString() string {
	return s.String()
}

func (s *DeleteVpcConnectionRequest) GetVpcConnectionId() *string {
	return s.VpcConnectionId
}

func (s *DeleteVpcConnectionRequest) SetVpcConnectionId(v string) *DeleteVpcConnectionRequest {
	s.VpcConnectionId = &v
	return s
}

func (s *DeleteVpcConnectionRequest) Validate() error {
	return dara.Validate(s)
}
