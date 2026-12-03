// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteVpcTunnelResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *DeleteVpcTunnelResponseBody
	GetRequestId() *string
	SetStatus(v string) *DeleteVpcTunnelResponseBody
	GetStatus() *string
	SetVpcTunnelId(v int64) *DeleteVpcTunnelResponseBody
	GetVpcTunnelId() *int64
}

type DeleteVpcTunnelResponseBody struct {
	// The request ID.
	//
	// example:
	//
	// A1B2C3D4-1234-5678-9012-E1F2G3H4I5J6
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The status of the VPC tunnel.
	//
	// example:
	//
	// deleted
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// The ID of the VPC tunnel.
	//
	// example:
	//
	// 1234567890
	VpcTunnelId *int64 `json:"VpcTunnelId,omitempty" xml:"VpcTunnelId,omitempty"`
}

func (s DeleteVpcTunnelResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DeleteVpcTunnelResponseBody) GoString() string {
	return s.String()
}

func (s *DeleteVpcTunnelResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DeleteVpcTunnelResponseBody) GetStatus() *string {
	return s.Status
}

func (s *DeleteVpcTunnelResponseBody) GetVpcTunnelId() *int64 {
	return s.VpcTunnelId
}

func (s *DeleteVpcTunnelResponseBody) SetRequestId(v string) *DeleteVpcTunnelResponseBody {
	s.RequestId = &v
	return s
}

func (s *DeleteVpcTunnelResponseBody) SetStatus(v string) *DeleteVpcTunnelResponseBody {
	s.Status = &v
	return s
}

func (s *DeleteVpcTunnelResponseBody) SetVpcTunnelId(v int64) *DeleteVpcTunnelResponseBody {
	s.VpcTunnelId = &v
	return s
}

func (s *DeleteVpcTunnelResponseBody) Validate() error {
	return dara.Validate(s)
}
