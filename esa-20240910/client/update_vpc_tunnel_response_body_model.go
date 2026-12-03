// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateVpcTunnelResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *UpdateVpcTunnelResponseBody
	GetRequestId() *string
	SetStatus(v string) *UpdateVpcTunnelResponseBody
	GetStatus() *string
	SetVpcTunnelId(v int64) *UpdateVpcTunnelResponseBody
	GetVpcTunnelId() *int64
}

type UpdateVpcTunnelResponseBody struct {
	// The ID of the request.
	//
	// example:
	//
	// A1B2C3D4-1234-5678-9012-E1F2G3H4I5J6
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The status of the VPC tunnel.
	//
	// example:
	//
	// active
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// The ID of the VPC tunnel.
	//
	// example:
	//
	// 1234567890
	VpcTunnelId *int64 `json:"VpcTunnelId,omitempty" xml:"VpcTunnelId,omitempty"`
}

func (s UpdateVpcTunnelResponseBody) String() string {
	return dara.Prettify(s)
}

func (s UpdateVpcTunnelResponseBody) GoString() string {
	return s.String()
}

func (s *UpdateVpcTunnelResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *UpdateVpcTunnelResponseBody) GetStatus() *string {
	return s.Status
}

func (s *UpdateVpcTunnelResponseBody) GetVpcTunnelId() *int64 {
	return s.VpcTunnelId
}

func (s *UpdateVpcTunnelResponseBody) SetRequestId(v string) *UpdateVpcTunnelResponseBody {
	s.RequestId = &v
	return s
}

func (s *UpdateVpcTunnelResponseBody) SetStatus(v string) *UpdateVpcTunnelResponseBody {
	s.Status = &v
	return s
}

func (s *UpdateVpcTunnelResponseBody) SetVpcTunnelId(v int64) *UpdateVpcTunnelResponseBody {
	s.VpcTunnelId = &v
	return s
}

func (s *UpdateVpcTunnelResponseBody) Validate() error {
	return dara.Validate(s)
}
