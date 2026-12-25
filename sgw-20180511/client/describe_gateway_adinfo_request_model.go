// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeGatewayADInfoRequest interface {
	dara.Model
	String() string
	GoString() string
	SetGatewayId(v string) *DescribeGatewayADInfoRequest
	GetGatewayId() *string
	SetSecurityToken(v string) *DescribeGatewayADInfoRequest
	GetSecurityToken() *string
}

type DescribeGatewayADInfoRequest struct {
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

func (s DescribeGatewayADInfoRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeGatewayADInfoRequest) GoString() string {
	return s.String()
}

func (s *DescribeGatewayADInfoRequest) GetGatewayId() *string {
	return s.GatewayId
}

func (s *DescribeGatewayADInfoRequest) GetSecurityToken() *string {
	return s.SecurityToken
}

func (s *DescribeGatewayADInfoRequest) SetGatewayId(v string) *DescribeGatewayADInfoRequest {
	s.GatewayId = &v
	return s
}

func (s *DescribeGatewayADInfoRequest) SetSecurityToken(v string) *DescribeGatewayADInfoRequest {
	s.SecurityToken = &v
	return s
}

func (s *DescribeGatewayADInfoRequest) Validate() error {
	return dara.Validate(s)
}
