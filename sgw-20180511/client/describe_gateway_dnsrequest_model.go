// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeGatewayDNSRequest interface {
	dara.Model
	String() string
	GoString() string
	SetGatewayId(v string) *DescribeGatewayDNSRequest
	GetGatewayId() *string
	SetSecurityToken(v string) *DescribeGatewayDNSRequest
	GetSecurityToken() *string
}

type DescribeGatewayDNSRequest struct {
	// The ID of the gateway.
	//
	// This parameter is required.
	//
	// example:
	//
	// gw-000eg44nmxbsfwbvq***
	GatewayId     *string `json:"GatewayId,omitempty" xml:"GatewayId,omitempty"`
	SecurityToken *string `json:"SecurityToken,omitempty" xml:"SecurityToken,omitempty"`
}

func (s DescribeGatewayDNSRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeGatewayDNSRequest) GoString() string {
	return s.String()
}

func (s *DescribeGatewayDNSRequest) GetGatewayId() *string {
	return s.GatewayId
}

func (s *DescribeGatewayDNSRequest) GetSecurityToken() *string {
	return s.SecurityToken
}

func (s *DescribeGatewayDNSRequest) SetGatewayId(v string) *DescribeGatewayDNSRequest {
	s.GatewayId = &v
	return s
}

func (s *DescribeGatewayDNSRequest) SetSecurityToken(v string) *DescribeGatewayDNSRequest {
	s.SecurityToken = &v
	return s
}

func (s *DescribeGatewayDNSRequest) Validate() error {
	return dara.Validate(s)
}
