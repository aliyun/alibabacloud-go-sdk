// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetVpcTunnelRequest interface {
	dara.Model
	String() string
	GoString() string
	SetVpcTunnelId(v int64) *GetVpcTunnelRequest
	GetVpcTunnelId() *int64
}

type GetVpcTunnelRequest struct {
	// The VPC tunnel ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1234567890
	VpcTunnelId *int64 `json:"VpcTunnelId,omitempty" xml:"VpcTunnelId,omitempty"`
}

func (s GetVpcTunnelRequest) String() string {
	return dara.Prettify(s)
}

func (s GetVpcTunnelRequest) GoString() string {
	return s.String()
}

func (s *GetVpcTunnelRequest) GetVpcTunnelId() *int64 {
	return s.VpcTunnelId
}

func (s *GetVpcTunnelRequest) SetVpcTunnelId(v int64) *GetVpcTunnelRequest {
	s.VpcTunnelId = &v
	return s
}

func (s *GetVpcTunnelRequest) Validate() error {
	return dara.Validate(s)
}
