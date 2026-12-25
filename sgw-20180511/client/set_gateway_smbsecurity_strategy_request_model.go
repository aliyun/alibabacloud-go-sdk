// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSetGatewaySMBSecurityStrategyRequest interface {
	dara.Model
	String() string
	GoString() string
	SetGatewayId(v string) *SetGatewaySMBSecurityStrategyRequest
	GetGatewayId() *string
	SetSecurityStrategy(v string) *SetGatewaySMBSecurityStrategyRequest
	GetSecurityStrategy() *string
	SetSecurityToken(v string) *SetGatewaySMBSecurityStrategyRequest
	GetSecurityToken() *string
	SetSmbEncryptStrategy(v string) *SetGatewaySMBSecurityStrategyRequest
	GetSmbEncryptStrategy() *string
}

type SetGatewaySMBSecurityStrategyRequest struct {
	// The ID of the gateway.
	//
	// This parameter is required.
	//
	// example:
	//
	// gw-0001xv7je3580031***
	GatewayId *string `json:"GatewayId,omitempty" xml:"GatewayId,omitempty"`
	// The security level. Valid values:
	//
	// - ClientNegotiated: client negotiation
	//
	// - EnforceSigning: enforced signing
	//
	// example:
	//
	// EnforceSigning
	SecurityStrategy *string `json:"SecurityStrategy,omitempty" xml:"SecurityStrategy,omitempty"`
	SecurityToken    *string `json:"SecurityToken,omitempty" xml:"SecurityToken,omitempty"`
	// The SMB encryption level. Valid values:
	//
	// - ClientNegotiated: client negotiation
	//
	// - EnforceEncryption: enforced encryption (AES-128-CCM)
	//
	// example:
	//
	// EnforceEncryption
	SmbEncryptStrategy *string `json:"SmbEncryptStrategy,omitempty" xml:"SmbEncryptStrategy,omitempty"`
}

func (s SetGatewaySMBSecurityStrategyRequest) String() string {
	return dara.Prettify(s)
}

func (s SetGatewaySMBSecurityStrategyRequest) GoString() string {
	return s.String()
}

func (s *SetGatewaySMBSecurityStrategyRequest) GetGatewayId() *string {
	return s.GatewayId
}

func (s *SetGatewaySMBSecurityStrategyRequest) GetSecurityStrategy() *string {
	return s.SecurityStrategy
}

func (s *SetGatewaySMBSecurityStrategyRequest) GetSecurityToken() *string {
	return s.SecurityToken
}

func (s *SetGatewaySMBSecurityStrategyRequest) GetSmbEncryptStrategy() *string {
	return s.SmbEncryptStrategy
}

func (s *SetGatewaySMBSecurityStrategyRequest) SetGatewayId(v string) *SetGatewaySMBSecurityStrategyRequest {
	s.GatewayId = &v
	return s
}

func (s *SetGatewaySMBSecurityStrategyRequest) SetSecurityStrategy(v string) *SetGatewaySMBSecurityStrategyRequest {
	s.SecurityStrategy = &v
	return s
}

func (s *SetGatewaySMBSecurityStrategyRequest) SetSecurityToken(v string) *SetGatewaySMBSecurityStrategyRequest {
	s.SecurityToken = &v
	return s
}

func (s *SetGatewaySMBSecurityStrategyRequest) SetSmbEncryptStrategy(v string) *SetGatewaySMBSecurityStrategyRequest {
	s.SmbEncryptStrategy = &v
	return s
}

func (s *SetGatewaySMBSecurityStrategyRequest) Validate() error {
	return dara.Validate(s)
}
