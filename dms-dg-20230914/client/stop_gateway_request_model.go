// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iStopGatewayRequest interface {
	dara.Model
	String() string
	GoString() string
	SetGatewayId(v string) *StopGatewayRequest
	GetGatewayId() *string
	SetGatewayInstanceId(v string) *StopGatewayRequest
	GetGatewayInstanceId() *string
}

type StopGatewayRequest struct {
	// The ID of the gateway.
	//
	// This parameter is required.
	//
	// example:
	//
	// dg-nmz841r7b681****
	GatewayId *string `json:"GatewayId,omitempty" xml:"GatewayId,omitempty"`
	// The ID of the gateway node instance.
	//
	// example:
	//
	// dg-node-hvsGB7qVCaaW****-v-0
	GatewayInstanceId *string `json:"GatewayInstanceId,omitempty" xml:"GatewayInstanceId,omitempty"`
}

func (s StopGatewayRequest) String() string {
	return dara.Prettify(s)
}

func (s StopGatewayRequest) GoString() string {
	return s.String()
}

func (s *StopGatewayRequest) GetGatewayId() *string {
	return s.GatewayId
}

func (s *StopGatewayRequest) GetGatewayInstanceId() *string {
	return s.GatewayInstanceId
}

func (s *StopGatewayRequest) SetGatewayId(v string) *StopGatewayRequest {
	s.GatewayId = &v
	return s
}

func (s *StopGatewayRequest) SetGatewayInstanceId(v string) *StopGatewayRequest {
	s.GatewayInstanceId = &v
	return s
}

func (s *StopGatewayRequest) Validate() error {
	return dara.Validate(s)
}
