// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeployGatewayRequest interface {
	dara.Model
	String() string
	GoString() string
	SetGatewayClass(v string) *DeployGatewayRequest
	GetGatewayClass() *string
	SetGatewayId(v string) *DeployGatewayRequest
	GetGatewayId() *string
	SetSecurityToken(v string) *DeployGatewayRequest
	GetSecurityToken() *string
}

type DeployGatewayRequest struct {
	// The gateway class. Valid values:
	//
	// - Basic
	//
	// - Standard
	//
	// - Enhanced
	//
	// - Advanced
	//
	// example:
	//
	// Basic
	GatewayClass *string `json:"GatewayClass,omitempty" xml:"GatewayClass,omitempty"`
	// The ID of the gateway.
	//
	// This parameter is required.
	//
	// example:
	//
	// gw-0001xv7je3580031y***
	GatewayId     *string `json:"GatewayId,omitempty" xml:"GatewayId,omitempty"`
	SecurityToken *string `json:"SecurityToken,omitempty" xml:"SecurityToken,omitempty"`
}

func (s DeployGatewayRequest) String() string {
	return dara.Prettify(s)
}

func (s DeployGatewayRequest) GoString() string {
	return s.String()
}

func (s *DeployGatewayRequest) GetGatewayClass() *string {
	return s.GatewayClass
}

func (s *DeployGatewayRequest) GetGatewayId() *string {
	return s.GatewayId
}

func (s *DeployGatewayRequest) GetSecurityToken() *string {
	return s.SecurityToken
}

func (s *DeployGatewayRequest) SetGatewayClass(v string) *DeployGatewayRequest {
	s.GatewayClass = &v
	return s
}

func (s *DeployGatewayRequest) SetGatewayId(v string) *DeployGatewayRequest {
	s.GatewayId = &v
	return s
}

func (s *DeployGatewayRequest) SetSecurityToken(v string) *DeployGatewayRequest {
	s.SecurityToken = &v
	return s
}

func (s *DeployGatewayRequest) Validate() error {
	return dara.Validate(s)
}
