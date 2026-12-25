// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpgradeGatewayRequest interface {
	dara.Model
	String() string
	GoString() string
	SetGatewayId(v string) *UpgradeGatewayRequest
	GetGatewayId() *string
	SetSecurityToken(v string) *UpgradeGatewayRequest
	GetSecurityToken() *string
}

type UpgradeGatewayRequest struct {
	// The gateway ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// gw-0001xv7je3580031y***
	GatewayId     *string `json:"GatewayId,omitempty" xml:"GatewayId,omitempty"`
	SecurityToken *string `json:"SecurityToken,omitempty" xml:"SecurityToken,omitempty"`
}

func (s UpgradeGatewayRequest) String() string {
	return dara.Prettify(s)
}

func (s UpgradeGatewayRequest) GoString() string {
	return s.String()
}

func (s *UpgradeGatewayRequest) GetGatewayId() *string {
	return s.GatewayId
}

func (s *UpgradeGatewayRequest) GetSecurityToken() *string {
	return s.SecurityToken
}

func (s *UpgradeGatewayRequest) SetGatewayId(v string) *UpgradeGatewayRequest {
	s.GatewayId = &v
	return s
}

func (s *UpgradeGatewayRequest) SetSecurityToken(v string) *UpgradeGatewayRequest {
	s.SecurityToken = &v
	return s
}

func (s *UpgradeGatewayRequest) Validate() error {
	return dara.Validate(s)
}
