// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeGatewaySMBSecurityStrategyRequest interface {
	dara.Model
	String() string
	GoString() string
	SetGatewayId(v string) *DescribeGatewaySMBSecurityStrategyRequest
	GetGatewayId() *string
	SetSecurityToken(v string) *DescribeGatewaySMBSecurityStrategyRequest
	GetSecurityToken() *string
}

type DescribeGatewaySMBSecurityStrategyRequest struct {
	// The gateway ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// gw-000c6hshwukkbryp****
	GatewayId     *string `json:"GatewayId,omitempty" xml:"GatewayId,omitempty"`
	SecurityToken *string `json:"SecurityToken,omitempty" xml:"SecurityToken,omitempty"`
}

func (s DescribeGatewaySMBSecurityStrategyRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeGatewaySMBSecurityStrategyRequest) GoString() string {
	return s.String()
}

func (s *DescribeGatewaySMBSecurityStrategyRequest) GetGatewayId() *string {
	return s.GatewayId
}

func (s *DescribeGatewaySMBSecurityStrategyRequest) GetSecurityToken() *string {
	return s.SecurityToken
}

func (s *DescribeGatewaySMBSecurityStrategyRequest) SetGatewayId(v string) *DescribeGatewaySMBSecurityStrategyRequest {
	s.GatewayId = &v
	return s
}

func (s *DescribeGatewaySMBSecurityStrategyRequest) SetSecurityToken(v string) *DescribeGatewaySMBSecurityStrategyRequest {
	s.SecurityToken = &v
	return s
}

func (s *DescribeGatewaySMBSecurityStrategyRequest) Validate() error {
	return dara.Validate(s)
}
