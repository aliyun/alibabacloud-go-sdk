// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeGatewayRequest interface {
	dara.Model
	String() string
	GoString() string
	SetGatewayId(v string) *DescribeGatewayRequest
	GetGatewayId() *string
	SetSecurityToken(v string) *DescribeGatewayRequest
	GetSecurityToken() *string
}

type DescribeGatewayRequest struct {
	// The gateway ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// gw-000eg44nmxbsfwbvq***
	GatewayId     *string `json:"GatewayId,omitempty" xml:"GatewayId,omitempty"`
	SecurityToken *string `json:"SecurityToken,omitempty" xml:"SecurityToken,omitempty"`
}

func (s DescribeGatewayRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeGatewayRequest) GoString() string {
	return s.String()
}

func (s *DescribeGatewayRequest) GetGatewayId() *string {
	return s.GatewayId
}

func (s *DescribeGatewayRequest) GetSecurityToken() *string {
	return s.SecurityToken
}

func (s *DescribeGatewayRequest) SetGatewayId(v string) *DescribeGatewayRequest {
	s.GatewayId = &v
	return s
}

func (s *DescribeGatewayRequest) SetSecurityToken(v string) *DescribeGatewayRequest {
	s.SecurityToken = &v
	return s
}

func (s *DescribeGatewayRequest) Validate() error {
	return dara.Validate(s)
}
