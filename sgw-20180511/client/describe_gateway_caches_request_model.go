// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeGatewayCachesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetGatewayId(v string) *DescribeGatewayCachesRequest
	GetGatewayId() *string
	SetSecurityToken(v string) *DescribeGatewayCachesRequest
	GetSecurityToken() *string
}

type DescribeGatewayCachesRequest struct {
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

func (s DescribeGatewayCachesRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeGatewayCachesRequest) GoString() string {
	return s.String()
}

func (s *DescribeGatewayCachesRequest) GetGatewayId() *string {
	return s.GatewayId
}

func (s *DescribeGatewayCachesRequest) GetSecurityToken() *string {
	return s.SecurityToken
}

func (s *DescribeGatewayCachesRequest) SetGatewayId(v string) *DescribeGatewayCachesRequest {
	s.GatewayId = &v
	return s
}

func (s *DescribeGatewayCachesRequest) SetSecurityToken(v string) *DescribeGatewayCachesRequest {
	s.SecurityToken = &v
	return s
}

func (s *DescribeGatewayCachesRequest) Validate() error {
	return dara.Validate(s)
}
