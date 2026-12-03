// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateVpcTunnelRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDescription(v string) *UpdateVpcTunnelRequest
	GetDescription() *string
	SetVpcTunnelId(v int64) *UpdateVpcTunnelRequest
	GetVpcTunnelId() *int64
}

type UpdateVpcTunnelRequest struct {
	// The description of the VPC tunnel. The description can be up to 512 characters in length.
	//
	// This parameter is required.
	//
	// example:
	//
	// Office VPC back-to-origin tunnel
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The ID of the VPC tunnel.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1234567890
	VpcTunnelId *int64 `json:"VpcTunnelId,omitempty" xml:"VpcTunnelId,omitempty"`
}

func (s UpdateVpcTunnelRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateVpcTunnelRequest) GoString() string {
	return s.String()
}

func (s *UpdateVpcTunnelRequest) GetDescription() *string {
	return s.Description
}

func (s *UpdateVpcTunnelRequest) GetVpcTunnelId() *int64 {
	return s.VpcTunnelId
}

func (s *UpdateVpcTunnelRequest) SetDescription(v string) *UpdateVpcTunnelRequest {
	s.Description = &v
	return s
}

func (s *UpdateVpcTunnelRequest) SetVpcTunnelId(v int64) *UpdateVpcTunnelRequest {
	s.VpcTunnelId = &v
	return s
}

func (s *UpdateVpcTunnelRequest) Validate() error {
	return dara.Validate(s)
}
