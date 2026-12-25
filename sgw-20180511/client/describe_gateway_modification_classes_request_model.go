// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeGatewayModificationClassesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetGatewayId(v string) *DescribeGatewayModificationClassesRequest
	GetGatewayId() *string
	SetSecurityToken(v string) *DescribeGatewayModificationClassesRequest
	GetSecurityToken() *string
}

type DescribeGatewayModificationClassesRequest struct {
	// The gateway ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// gw-0001xv7je3580031***
	GatewayId     *string `json:"GatewayId,omitempty" xml:"GatewayId,omitempty"`
	SecurityToken *string `json:"SecurityToken,omitempty" xml:"SecurityToken,omitempty"`
}

func (s DescribeGatewayModificationClassesRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeGatewayModificationClassesRequest) GoString() string {
	return s.String()
}

func (s *DescribeGatewayModificationClassesRequest) GetGatewayId() *string {
	return s.GatewayId
}

func (s *DescribeGatewayModificationClassesRequest) GetSecurityToken() *string {
	return s.SecurityToken
}

func (s *DescribeGatewayModificationClassesRequest) SetGatewayId(v string) *DescribeGatewayModificationClassesRequest {
	s.GatewayId = &v
	return s
}

func (s *DescribeGatewayModificationClassesRequest) SetSecurityToken(v string) *DescribeGatewayModificationClassesRequest {
	s.SecurityToken = &v
	return s
}

func (s *DescribeGatewayModificationClassesRequest) Validate() error {
	return dara.Validate(s)
}
