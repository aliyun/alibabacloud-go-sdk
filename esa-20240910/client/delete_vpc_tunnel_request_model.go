// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteVpcTunnelRequest interface {
	dara.Model
	String() string
	GoString() string
	SetVpcTunnelId(v int64) *DeleteVpcTunnelRequest
	GetVpcTunnelId() *int64
}

type DeleteVpcTunnelRequest struct {
	// The ID of the VPC tunnel. The tunnel must be in the active state, and its routes must not be referenced by DNS records or source address pools.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1234567890
	VpcTunnelId *int64 `json:"VpcTunnelId,omitempty" xml:"VpcTunnelId,omitempty"`
}

func (s DeleteVpcTunnelRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteVpcTunnelRequest) GoString() string {
	return s.String()
}

func (s *DeleteVpcTunnelRequest) GetVpcTunnelId() *int64 {
	return s.VpcTunnelId
}

func (s *DeleteVpcTunnelRequest) SetVpcTunnelId(v int64) *DeleteVpcTunnelRequest {
	s.VpcTunnelId = &v
	return s
}

func (s *DeleteVpcTunnelRequest) Validate() error {
	return dara.Validate(s)
}
