// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteGatewayInstanceRequest interface {
	dara.Model
	String() string
	GoString() string
	SetGatewayId(v string) *DeleteGatewayInstanceRequest
	GetGatewayId() *string
	SetGatewayInstanceId(v string) *DeleteGatewayInstanceRequest
	GetGatewayInstanceId() *string
	SetRegionId(v string) *DeleteGatewayInstanceRequest
	GetRegionId() *string
}

type DeleteGatewayInstanceRequest struct {
	// The gateway ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// dg-nmz841r7b681****
	GatewayId *string `json:"GatewayId,omitempty" xml:"GatewayId,omitempty"`
	// The gateway node ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// dg-node-QeH6VfT8GRnPrYWX****
	GatewayInstanceId *string `json:"GatewayInstanceId,omitempty" xml:"GatewayInstanceId,omitempty"`
	// The region where the gateway is located.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
}

func (s DeleteGatewayInstanceRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteGatewayInstanceRequest) GoString() string {
	return s.String()
}

func (s *DeleteGatewayInstanceRequest) GetGatewayId() *string {
	return s.GatewayId
}

func (s *DeleteGatewayInstanceRequest) GetGatewayInstanceId() *string {
	return s.GatewayInstanceId
}

func (s *DeleteGatewayInstanceRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *DeleteGatewayInstanceRequest) SetGatewayId(v string) *DeleteGatewayInstanceRequest {
	s.GatewayId = &v
	return s
}

func (s *DeleteGatewayInstanceRequest) SetGatewayInstanceId(v string) *DeleteGatewayInstanceRequest {
	s.GatewayInstanceId = &v
	return s
}

func (s *DeleteGatewayInstanceRequest) SetRegionId(v string) *DeleteGatewayInstanceRequest {
	s.RegionId = &v
	return s
}

func (s *DeleteGatewayInstanceRequest) Validate() error {
	return dara.Validate(s)
}
