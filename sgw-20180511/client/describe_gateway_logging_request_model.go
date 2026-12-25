// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeGatewayLoggingRequest interface {
	dara.Model
	String() string
	GoString() string
	SetGatewayId(v string) *DescribeGatewayLoggingRequest
	GetGatewayId() *string
	SetSecurityToken(v string) *DescribeGatewayLoggingRequest
	GetSecurityToken() *string
}

type DescribeGatewayLoggingRequest struct {
	// The gateway ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// gw-000eg44nmxbsfwb***
	GatewayId     *string `json:"GatewayId,omitempty" xml:"GatewayId,omitempty"`
	SecurityToken *string `json:"SecurityToken,omitempty" xml:"SecurityToken,omitempty"`
}

func (s DescribeGatewayLoggingRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeGatewayLoggingRequest) GoString() string {
	return s.String()
}

func (s *DescribeGatewayLoggingRequest) GetGatewayId() *string {
	return s.GatewayId
}

func (s *DescribeGatewayLoggingRequest) GetSecurityToken() *string {
	return s.SecurityToken
}

func (s *DescribeGatewayLoggingRequest) SetGatewayId(v string) *DescribeGatewayLoggingRequest {
	s.GatewayId = &v
	return s
}

func (s *DescribeGatewayLoggingRequest) SetSecurityToken(v string) *DescribeGatewayLoggingRequest {
	s.SecurityToken = &v
	return s
}

func (s *DescribeGatewayLoggingRequest) Validate() error {
	return dara.Validate(s)
}
